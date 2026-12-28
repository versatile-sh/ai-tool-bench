import type { LanguageId } from '../languages.ts'
import { suites, type Suite } from '../suites.ts'
import { ENOUGH } from './front.ts'
import { labelOf } from './labels.ts'
import { saidOf } from './said.ts'
import { BETTER, MEASURES, type MeasureWords } from './measures.ts'
import type { Case, Item, MetricSpec, Role, Verdict } from './model.ts'
import { round, spreadOf, type Spread } from './spread.ts'
import type { Words } from './status.ts'
import { caseOf } from './store.server.ts'
import { seenOf } from './seen.ts'

/** The typical change of a side against the reference, and in how many items it did better, worse or the same. */
export type Change = {
  typical?: number
  interval?: [number, number]
  better?: number
  worse?: number
  equal?: number
  verdict: Verdict
  says?: Words
  /** Why there is no range, when the test has too few items for one. */
  few?: Words
  /** The smallest change the test could have proven, when this one is not proven. */
  seen?: Words
}

export type SideNumbers = {
  arm: string
  name: Record<LanguageId, string>
  role: Role
  spread?: Spread
  change?: Change
}

export type MeasureNumbers = {
  metric: string
  words: MeasureWords
  better: 'lower' | 'higher'
  direction: Words
  sides: SideNumbers[]
}

export type Done = { check: string; passed: number; total: number }

/** One item for a chart: what each side used, how that changed against the reference and whether the job was done. */
export type JobRow = {
  item: string
  title?: string
  href?: string
  sides: Record<string, { value?: number; change?: number; done: Done[] }>
}

export type Numbers = {
  eval: string
  reference: string
  sides: { arm: string; name: Record<LanguageId, string>; role: Role }[]
  measures: MeasureNumbers[]
}

const TOO_FEW: Words = { en: 'too few tests to say', 'pt-br': 'poucos testes para dizer' }

/** The items the engine scores: all that every side measured. Outside of a recording only those above zero on every side, if there are any. */
export function shared(entry: Case, metric: string): Item[] {
  const where = (counts: (value: number) => boolean) =>
    entry.items.filter((item) =>
      entry.arms.every((arm) => {
        const value = item.metrics[metric]?.[arm.name]
        return typeof value === 'number' && counts(value)
      }),
    )
  const measured = where(() => true)
  const above = where((value) => value > 0)
  return above.length > 0 && !measured.some((item) => item.paired) ? above : measured
}

const valuesOf = (items: Item[], metric: string, arm: string): number[] =>
  items.flatMap((item) => item.metrics[metric]?.[arm] ?? [])

function spreadFor(entry: Case, metric: string, arm: string): Spread | undefined {
  const computed = spreadOf(valuesOf(shared(entry, metric), metric, arm))
  const stored = entry.standings.find((standing) => standing.arm === arm)?.scores[metric]
  if (!computed || !stored) return computed
  const { min = computed.min, p25 = computed.p25, p75 = computed.p75 } = stored
  const { p90 = computed.p90, max = computed.max, n, mean, median, total } = stored
  return { n, mean, median, total, min, p25, p75, p90, max }
}

export const referenceArm = (suite: Suite, entry: Case): string =>
  suite.reference[entry.id] ?? entry.arms.find((arm) => arm.role === 'baseline')?.name ?? ''

function changeFor(entry: Case, metric: string, arm: string, reference: string): Change | undefined {
  const found = entry.comparisons.find((c) => c.arm === arm && c.against === reference)?.metrics[metric]
  if (!found) return undefined
  const { typicalChange, interval, better, worse, equal, verdict, says, independent } = found
  const few =
    interval === undefined && independent !== undefined && independent < ENOUGH ? TOO_FEW : undefined
  const seen = seenOf(found)
  return { typical: typicalChange, interval, better, worse, equal, verdict, says: saidOf(says), few, seen }
}

const orderedArms = (suite: Suite, entry: Case) => {
  const reference = referenceArm(suite, entry)
  return entry.arms.toSorted((a, b) => Number(b.name === reference) - Number(a.name === reference))
}

function measureOf(suite: Suite, entry: Case, spec: MetricSpec): MeasureNumbers[] {
  const words = MEASURES[spec.name]
  if (!words) return []
  const reference = referenceArm(suite, entry)
  const sides = orderedArms(suite, entry).map((arm) => ({
    arm: arm.name,
    name: labelOf(suite, entry, arm.name),
    role: arm.name === reference ? ('baseline' as const) : arm.role,
    spread: spreadFor(entry, spec.name, arm.name),
    change: arm.name === reference ? undefined : changeFor(entry, spec.name, arm.name, reference),
  }))
  return sides.some((side) => side.spread)
    ? [{ metric: spec.name, words, better: spec.better, direction: BETTER[spec.better], sides }]
    : []
}

const find = (id: string | undefined, tool?: string): { suite: Suite; entry: Case } | undefined => {
  for (const suite of suites) {
    const entry = id === undefined ? undefined : caseOf(suite, id, tool)
    if (entry) return { suite, entry }
  }
  return undefined
}

/** Every measure of one eval, side by side, the reference first. */
export function numbersOf(id: string | undefined, tool?: string): Numbers | undefined {
  const found = find(id, tool)
  if (!found) return undefined
  const { suite, entry } = found
  const reference = referenceArm(suite, entry)
  return {
    eval: entry.id,
    reference,
    sides: orderedArms(suite, entry).map((arm) => ({
      arm: arm.name,
      name: labelOf(suite, entry, arm.name),
      role: arm.name === reference ? 'baseline' : arm.role,
    })),
    measures: entry.metrics.filter((spec) => !spec.yesNo).flatMap((spec) => measureOf(suite, entry, spec)),
  }
}

/** The items of one eval for a chart of one measure, or of its checks alone when no measure is named. */
export function jobRows(id: string | undefined, metric?: string, tool?: string): JobRow[] {
  const found = find(id, tool)
  if (!found) return []
  const { suite, entry } = found
  const reference = referenceArm(suite, entry)
  return entry.items.map((item) => {
    const base = metric ? item.metrics[metric]?.[reference] : undefined
    return {
      item: item.id,
      title: item.title,
      href:
        Object.keys(item.texts).length > 0
          ? `/${suite.id}/${entry.tool}/${entry.id}/${item.slug}`
          : undefined,
      sides: Object.fromEntries(
        entry.arms.map(({ name }) => {
          const value = metric ? item.metrics[metric]?.[name] : undefined
          const change =
            name !== reference && value !== undefined && base
              ? round(((value - base) / base) * 100)
              : undefined
          const done = Object.entries(item.outcomes).flatMap(([check, byArm]) => {
            const result = byArm[name]
            return result ? [{ check, ...result }] : []
          })
          return [name, { value, change, done }]
        }),
      ),
    }
  })
}

/** Reuse the published comparison for the checked or unchecked tasks alone. */
export function seriesOf(id: string, checked?: boolean, tool?: string) {
  const found = find(id, tool)!
  const { suite, entry } = found
  const part = entry.parts.find((p) => p.checked === checked)
  const check = entry.standings.flatMap((s) => Object.keys(s.quality))[0]
  const included = (item: Item) =>
    !part || Boolean(check && Object.keys(item.outcomes[check] ?? {}).length) === checked
  const filtered: Case = part
    ? {
        ...entry,
        items: entry.items.filter(included),
        standings: part.standings,
        comparisons: entry.comparisons.map((c) =>
          Object.assign({}, c, { metrics: c.groups.find((g) => g.name === part.name)?.metrics ?? {} }),
        ),
      }
    : entry
  const measures = part
    ? filtered.metrics.filter((spec) => !spec.yesNo).flatMap((spec) => measureOf(suite, filtered, spec))
    : numbersOf(id, tool)!.measures
  const reference = referenceArm(suite, entry)
  const withJobs = (m: (typeof measures)[number]) => {
    const rows = jobRows(id, m.metric, tool)
      .filter((_, i) => included(entry.items[i]!))
      .map((row) => ({
        item: row.item,
        href: row.href,
        sides: Object.fromEntries(
          Object.entries(row.sides).map(([arm, { value, change }]) => [arm, { value, change }]),
        ),
      }))
    const sides = m.sides.map((s) => {
      const jobs = rows.flatMap((row) => {
        const [before, own] = [row.sides[reference]?.value, row.sides[s.arm]]
        return before === undefined || own?.value === undefined
          ? []
          : [own.change ?? Math.sign(own.value - before)]
      })
      const c = s.change
      const counted =
        c?.better !== undefined &&
        c.worse !== undefined &&
        c.equal !== undefined &&
        c.better + c.worse + c.equal === jobs.length
      const better = jobs.filter((v) => (m.better === 'lower' ? v < 0 : v > 0)).length
      const equal = jobs.filter((v) => v === 0).length
      return Object.assign({}, s, {
        jobs: counted
          ? { better: c.better!, equal: c.equal!, worse: c.worse! }
          : { better, equal, worse: jobs.length - better - equal },
      })
    })
    return { ...m, rows, sides }
  }
  return measures.map(withJobs)
}
