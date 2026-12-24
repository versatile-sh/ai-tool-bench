import type { Role } from '../data/model.ts'
import { casesPt } from '../i18n/cases.pt.ts'

/** A sentence that the site has in both languages, so that no invented test is held back for its words. */
export const [SENTENCE = ''] = Object.keys(casesPt)

/** One side of an invented test, with one entry for each example. */
export type InventedSide = {
  name: string
  role: Role
  /** What it takes. */
  values: number[]
  /** How many facts are left; without it all of them. */
  kept?: number[]
  /** What it prints; nothing for a text that is measured and not published. */
  texts?: (string | undefined)[]
  /** What one types for it; without it the command of the example. */
  command?: string
}

export type Invented = {
  /** A test that the site has words for; its result here is invented all the same. */
  id: string
  metric?: string
  /** What each example is called; without it they are numbered. */
  names?: string[]
  /** How many facts each example holds, and the pattern that finds them in the texts. */
  wanted: number[]
  facts?: string
  commands?: string[]
  /** The side without the tool stands first. */
  sides: [InventedSide, ...InventedSide[]]
  /** Whether a held quality is claimed for more than these examples. */
  general?: boolean
  /** The words of the benchmark for a proven saving. */
  says?: string
  more?: object
}

const sum = (values: number[]): number => values.reduce((total, value) => total + value, 0)

const inPercent = (ratio: number): number => Math.round(1000 * (ratio - 1)) / 10

/** What a benchmark would say about two sides, added up from their examples. */
function pairOf(
  { metric = 'tokens', wanted, general = true, says }: Invented,
  own: InventedSide,
  base: InventedSide,
) {
  const ratios = own.values.map((value, index) => value / (base.values[index] ?? value))
  const typical = inPercent(Math.exp(sum(ratios.map(Math.log)) / ratios.length))
  const moved = Math.abs(typical) >= 1
  const [all, kept] = [sum(wanted), sum(own.kept ?? wanted)]
  const count = (side: InventedSide) => ({ passed: sum(side.kept ?? wanted), total: all })
  return {
    arm: own.name,
    against: base.name,
    state: !moved
      ? 'no-change'
      : typical > 0
        ? 'costs-more'
        : kept < all
          ? 'saves-quality-lost'
          : 'saves-quality-held',
    facts_kept: kept,
    facts_wanted: all,
    metrics: {
      [metric]: {
        n: ratios.length,
        dropped: 0,
        independent: ratios.length,
        reference_total: sum(base.values),
        candidate_total: sum(own.values),
        total_change_pct: inPercent(sum(own.values) / sum(base.values)),
        median_change_pct: typical,
        geomean_change_pct: typical,
        ci95_pct: [typical - 5, typical + 5],
        better: ratios.filter((ratio) => ratio < 1).length,
        worse: ratios.filter((ratio) => ratio > 1).length,
        equal: ratios.filter((ratio) => ratio === 1).length,
        verdict: moved ? (typical < 0 ? 'improves' : 'worsens') : 'no change',
        ...(moved && typical < 0 && says && { says }),
      },
    },
    outcomes: {
      'information still visible': {
        reference: count(base),
        candidate: count(own),
        verdict: kept < all ? 'worse' : 'held',
        pairs: { general },
      },
    },
  }
}

const fileOf = (example: string, side: InventedSide): string => `${example}.${side.name}.txt`

const PRIVATE = { characters: 812, sha256: 'ab', withheld: 'holds the e-mail address of a person' }

/** The files of a test of texts with invented numbers: its result, its case and what each side printed. */
export function invented(test: Invented): Record<string, string> {
  const { id, metric = 'tokens', wanted, facts, commands = [], sides, more } = test
  const names = test.names ?? wanted.map((_, index) => `example-${index + 1}`)
  const [base, ...others] = sides
  const candidates = others.filter(({ role }) => role === 'candidate')
  const controls = others.filter(({ role }) => role === 'control')
  const each = <T>(value: (side: InventedSide) => T): Record<string, T> =>
    Object.fromEntries(sides.map((side) => [side.name, value(side)]))
  const result = {
    id,
    title: SENTENCE,
    question: SENTENCE,
    evidence: 'executed',
    harness: { board: SENTENCE, quality: SENTENCE, model: 'none', measured_by_kind: 'this-bench' },
    arms: sides.map(({ name, role }) => ({ name, role })),
    metric_specs: [{ name: metric }],
    standings: sides.map((side) => ({
      arm: side.name,
      role: side.role,
      quality: { 'information still visible': { passed: sum(side.kept ?? wanted), total: sum(wanted) } },
      scores: {
        [metric]: {
          n: names.length,
          total: sum(side.values),
          mean: sum(side.values) / names.length,
          change_pct: pairOf(test, side, base).metrics[metric]?.geomean_change_pct,
        },
      },
    })),
    comparisons: others
      .map((own) => pairOf(test, own, base))
      .concat(candidates.flatMap((own) => controls.map((control) => pairOf(test, own, control)))),
    items: names.map((name, index) => ({
      id: name,
      commands: each(({ command }) => command ?? commands[index] ?? `cat ${name}`),
      metrics: { [metric]: each(({ values }) => values[index]) },
      facts: { wanted: wanted[index], ...each(({ kept = wanted }) => kept[index]) },
      ...(base.texts && {
        texts: each((side) => [side.texts?.[index] === undefined ? PRIVATE : { file: fileOf(name, side) }]),
      }),
    })),
    ...more,
  }
  const patterns = names.flatMap((name) =>
    facts === undefined ? [] : [`[[items]]\nid = "${name}"\nfacts = '${facts}'\n`],
  )
  const texts = sides.flatMap((side) =>
    (side.texts ?? []).flatMap((text, index) =>
      text === undefined ? [] : [[`results/evidence/${id}/${fileOf(names[index] ?? '', side)}`, text]],
    ),
  )
  return {
    [`results/${id}.json`]: JSON.stringify(result),
    [`cases/${id}/case.toml`]: [
      `id = "${id}"\n[harness]\nmeasured_by_kind = "this-bench"\n`,
      ...patterns,
    ].join('\n'),
    ...Object.fromEntries(texts),
  }
}
