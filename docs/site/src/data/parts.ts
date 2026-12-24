import type { Comparison, Item, Part, Score, Standing, State, Verdict } from './model.ts'

const UNCHECKED: Record<Verdict, State> = {
  improves: 'saves-quality-not-measured',
  worsens: 'costs-more',
  'not proven': 'saving-not-proven',
  'no change': 'no-change',
  'no data': 'no-data',
  'too few to tell': 'too-few-to-tell',
}

const median = (values: number[]): number => {
  const sorted = values.toSorted((a, b) => a - b)
  const half = Math.floor(sorted.length / 2)
  return sorted.length % 2 === 1 ? (sorted[half] ?? 0) : ((sorted[half - 1] ?? 0) + (sorted[half] ?? 0)) / 2
}

function scoreOf(items: Item[], metric: string, arm: string): Score | undefined {
  const values = items.flatMap((item) => item.metrics[metric]?.[arm] ?? [])
  if (values.length === 0) return undefined
  const total = values.reduce((sum, value) => sum + value, 0)
  return { n: values.length, total, mean: total / values.length, median: median(values) }
}

/** Below this many jobs a part cannot prove anything, so it is not set apart. */
const FEWEST = 6

/** The jobs with a quality check and the jobs without one, apart, when the engine compares them apart. */
export function partsOf(standings: Standing[], comparisons: Comparison[], items: Item[]): Part[] {
  const check = standings.flatMap((standing) => Object.keys(standing.quality))[0]
  const baseline = standings.find((standing) => standing.role === 'baseline')?.arm
  if (!check || !baseline) return []
  const groupOf = (arm: string, checked: boolean) =>
    comparisons
      .find((c) => c.arm === arm && c.against === baseline)
      ?.groups.find((group) => group.name === `${checked ? 'with' : 'without'} ${check}`)
  if (!comparisons.some((c) => groupOf(c.arm, true)) || !comparisons.some((c) => groupOf(c.arm, false)))
    return []
  const jobsOf = (checked: boolean): Item[] =>
    items.filter(
      (item) =>
        Object.keys(item.outcomes[check] ?? {}).length > 0 === checked &&
        Object.values(item.metrics).some((byArm) => byArm[baseline] !== undefined),
    )
  if (jobsOf(true).length < FEWEST || jobsOf(false).length < FEWEST) return []
  return [true, false].map((checked) => {
    const own = jobsOf(checked)
    return {
      name: `${checked ? 'with' : 'without'} ${check}`,
      checked,
      items: own.length,
      standings: standings.map((standing) => {
        const group = standing.arm === baseline ? undefined : groupOf(standing.arm, checked)
        const scores = Object.fromEntries(
          Object.keys(standing.scores).flatMap((metric): [string, Score][] => {
            const score = scoreOf(own, metric, standing.arm)
            const paired = group?.metrics[metric]
            return score
              ? [
                  [
                    metric,
                    Object.assign(score, { change: paired?.typicalChange, interval: paired?.interval }),
                  ],
                ]
              : []
          }),
        )
        const whole = comparisons.find((c) => c.arm === standing.arm && c.against === baseline)
        const deciding = group ? Object.values(group.metrics)[0] : undefined
        return {
          arm: standing.arm,
          role: standing.role,
          quality: checked ? standing.quality : {},
          scores,
          state: checked ? whole?.state : deciding && UNCHECKED[deciding.verdict],
        }
      }),
    }
  })
}
