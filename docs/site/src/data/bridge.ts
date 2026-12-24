import type { Arm, Case, Item, Score, Standing } from './model.ts'
import { spreadOf } from './spread.ts'

type Count = { passed: number; total: number }

const add = (into: Record<string, Count>, name: string, passed: number, total: number): void => {
  const found = into[name] ?? { passed: 0, total: 0 }
  into[name] = { passed: found.passed + passed, total: found.total + total }
}

function qualityOf(entry: Case, arm: string, shared: (metric: string) => Item[]): Standing['quality'] {
  const counts: Record<string, Count> = {}
  for (const item of entry.items) {
    const facts = item.facts?.arms[arm]
    if (item.facts && facts !== undefined) add(counts, 'information still visible', facts, item.facts.wanted)
    for (const [check, byArm] of Object.entries(item.outcomes)) {
      const found = byArm[arm]
      if (found) add(counts, check, found.passed, found.total)
    }
  }
  for (const { name, yesNo } of entry.metrics)
    if (yesNo) for (const item of shared(name)) add(counts, name, item.metrics[name]?.[arm] ?? 0, 1)
  return Object.fromEntries(
    Object.entries(counts).map(([name, { passed, total }]) => [
      name,
      { passed, total, pct: (passed / total) * 100 },
    ]),
  )
}

function scoresOf(entry: Case, arm: string, shared: (metric: string) => Item[]): Record<string, Score> {
  const reference = entry.arms.find((side) => side.role === 'baseline')?.name
  const compared = entry.comparisons.find((c) => c.arm === arm && c.against === reference)
  return Object.fromEntries(
    entry.metrics
      .filter((metric) => !metric.yesNo)
      .flatMap(({ name }): [string, Score][] => {
        const spread = spreadOf(shared(name).flatMap((item) => item.metrics[name]?.[arm] ?? []))
        const change = compared?.metrics[name]
        return spread
          ? [[name, { ...spread, change: change?.typicalChange, interval: change?.interval }]]
          : []
      }),
  )
}

/**
 * Gives a result of the older shape the sides and the scores that it does not carry: roles from the case file,
 * numbers from its own items. Nothing is changed in a result that already has them.
 */
export function withStandings(entry: Case, declared: Arm[]): Case {
  if (entry.standings.length > 0 || declared.length === 0) return entry
  const arms = declared.filter(({ name }) =>
    entry.items.some((item) => Object.values(item.metrics).some((byArm) => byArm[name] !== undefined)),
  )
  if (arms.length === 0) return entry
  const sided = { ...entry, arms }
  const shared = (metric: string): Item[] => {
    const yesNo = entry.metrics.find((spec) => spec.name === metric)?.yesNo === true
    return entry.items.filter((item) =>
      arms.every(({ name }) => {
        const value = item.metrics[metric]?.[name]
        return value !== undefined && value !== null && (yesNo || value > 0)
      }),
    )
  }
  return {
    ...sided,
    sidesFromItems: true,
    standings: arms.map(({ name, role }) => ({
      arm: name,
      role,
      quality: qualityOf(sided, name, shared),
      scores: scoresOf(sided, name, shared),
    })),
  }
}
