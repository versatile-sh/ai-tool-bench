import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { duel, shareDuel } from '../data/duel.ts'
import { groupOf } from '../data/ledger.server.ts'
import { seriesOf } from '../data/numbers.server.ts'
import { caseOf } from '../data/store.server.ts'
import { suiteById } from '../suites.ts'
import { fileAt } from './files.server.ts'
import { SENTENCE } from './invented.ts'
import { absent } from './say.ts'
import { oneByOne } from './sums.ts'
import { trial } from './trial.ts'
import { faults } from './validate.ts'

type Found = Record<string, unknown>

const TEST = 'work-toon'
const RIGHT = 'right answer'
const CLEAN = 'nothing false beside the answer'
const PRICE = 'cost in dollars'
const TIME = 'total time in ms'
const WRONG = 'wrong statements in the answer'
const READ = 'facts kept in what the agent read in percent'

/** What each side takes for six jobs. All of it is invented, and most jobs have no wrong statement. */
const VALUES = {
  json: {
    [PRICE]: [10, 10, 10, 10, 10, 10],
    [TIME]: [40, 40, 40, 40, 40, 40],
    [WRONG]: [0, 0, 0, 0.2, 0, 0],
  },
  toon: { [PRICE]: [8, 8, 8, 8, 8, 8], [TIME]: [39, 39, 39, 39, 39, 39], [WRONG]: [0, 0.1, 0.1, 0.3, 0, 0] },
}

const SIDES = [
  { name: 'json', role: 'baseline', clean: 30, values: VALUES.json },
  { name: 'toon', role: 'candidate', clean: 28, values: VALUES.toon },
] as const

const MEASURES = [PRICE, TIME, WRONG] as const

const sum = (values: readonly number[]): number => values.reduce((total, value) => total + value, 0)

const rate = (passed: number) => ({ passed, total: 30, pct: (100 * passed) / 30 })

const totalsOf = (measure: (typeof MEASURES)[number]) => ({
  n: 6,
  dropped: 0,
  independent: 6,
  reference_total: sum(VALUES.json[measure]),
  candidate_total: sum(VALUES.toon[measure]),
})

const changed = (change: number, verdict: string) => ({
  total_change_pct: change,
  median_change_pct: change,
  geomean_change_pct: change,
  ci95_pct: [change, change],
  better: 6,
  worse: 0,
  equal: 0,
  verdict,
})

const RESULT = {
  id: TEST,
  title: SENTENCE,
  question: SENTENCE,
  evidence: 'recorded',
  harness: { board: SENTENCE, model: 'claude-sonnet-5-6', quality: SENTENCE, measured_by_kind: 'this-bench' },
  arms: SIDES.map(({ name, role }) => ({ name, role })),
  metric_specs: [
    ...[...MEASURES, READ].map((name) => ({ name })),
    ...[RIGHT, CLEAN].map((name) => ({ name, yes_no: true })),
  ],
  standings: SIDES.map(({ name, role, clean, values }) => ({
    arm: name,
    role,
    quality: { [RIGHT]: rate(30), [CLEAN]: rate(clean) },
    scores: Object.fromEntries(
      MEASURES.map((measure) => [
        measure,
        { n: 6, total: sum(values[measure]), mean: sum(values[measure]) / 6 },
      ]),
    ),
  })),
  comparisons: [
    {
      arm: 'toon',
      against: 'json',
      state: 'saves-quality-held',
      metrics: {
        [PRICE]: { ...totalsOf(PRICE), ...changed(-20, 'improves') },
        [TIME]: { ...totalsOf(TIME), ...changed(-2.5, 'not asked') },
        [WRONG]: { ...totalsOf(WRONG), only_totals: 'most jobs have none', verdict: 'no verdict' },
        [READ]: { n: 0, dropped: 6, independent: 0, verdict: 'no data' },
      },
      outcomes: {
        [RIGHT]: { reference: rate(30), candidate: rate(30), verdict: 'held' },
        [CLEAN]: { reference: rate(30), candidate: rate(28), verdict: 'not asked' },
      },
    },
  ],
  items: VALUES.json[PRICE].map((_, index) => ({
    id: `job-${index + 1}`,
    metrics: Object.fromEntries(
      MEASURES.map((measure) => [
        measure,
        Object.fromEntries(SIDES.map(({ name, values }) => [name, values[measure][index]])),
      ]),
    ),
    outcomes: {
      [RIGHT]: Object.fromEntries(SIDES.map(({ name }) => [name, { passed: 5, total: 5 }])),
    },
  })),
}

const isFound = (value: unknown): value is Found => typeof value === 'object' && value !== null

const read = (path: string): Found => {
  const parsed: unknown = JSON.parse(fileAt(path)?.body ?? 'null')
  if (!isFound(parsed)) throw new Error(`${path} holds nothing`)
  return parsed
}

/** What stands at some place of a file, step by step. */
const at = (value: unknown, ...steps: (string | number)[]): unknown =>
  steps.reduce<unknown>((found, step) => (isFound(found) ? found[step] : undefined), value)

const file = (): Found => read(`/data/v1/tests/toon/${TEST}.json`)

const measureOf = (name: string): unknown =>
  [at(file(), 'results', 0, 'measures')].flat().find((one) => at(one, 'measure') === name)

describe('the example in the middle', () => {
  test('is found among all of them, also where the side without the tool has nothing', () => {
    expect(
      oneByOne([
        [0, 0],
        [0, 0],
        [4, 2],
        [0, 0],
        [4, 6],
      ]).middle_change_pct,
    ).toBe(0)
    expect(
      oneByOne([
        [0, 1],
        [0, 2],
        [4, 6],
      ]).middle_change_pct,
    ).toEqual(
      absent(
        'The example in the middle has nothing without the tool, so its change has no percentage.',
        'O exemplo do meio não tem nada sem a ferramenta, então a mudança não tem porcentagem.',
      ),
    )
  })
})

describe('numbers that the benchmark shows and claims nothing about', () => {
  const folder = trial({
    [`results/${TEST}.json`]: JSON.stringify(RESULT),
    [`cases/${TEST}/case.toml`]: `id = "${TEST}"\n[harness]\nmeasured_by_kind = "this-bench"\n`,
  })
  beforeAll(folder.begin)
  afterAll(folder.end)

  test('keep the word of the benchmark in the file for programs', () => {
    expect(at(measureOf(PRICE), 'verdict')).toBe('improves')
    expect(at(measureOf(TIME), 'verdict')).toBe('not asked')
    expect(at(measureOf(WRONG), 'verdict')).toBe('no verdict')
    expect(at(file(), 'results', 0, 'checks')).toMatchObject([
      { check: RIGHT, verdict: 'held' },
      { check: CLEAN, verdict: 'not asked' },
    ])
  })

  test('say why a change is missing, and what nobody counted is never a zero', () => {
    const totals = { not_measured: { en: expect.stringContaining('only the totals say something') } }
    expect(measureOf(WRONG)).toMatchObject({
      without_total: 0.2,
      with_total: 0.5,
      change_pct: totals,
      typical_range_pct: totals,
      independent_better: totals,
      independent_worse: totals,
      middle_change_pct: 25,
      examples_same: 3,
      examples_more: 3,
    })
    expect(measureOf(READ)).toMatchObject({
      without_total: { not_measured: { en: 'No example has this number on both sides.' } },
      middle_change_pct: { not_measured: { en: 'No example has this number on both sides.' } },
    })
    expect(measureOf(TIME)).toMatchObject({ middle_change_pct: -2.5 })
  })

  test('stand in the short table as numbers without a verdict', () => {
    const rows = [at(file(), 'summary')].flat()
    const judged = (measure: string): unknown =>
      at(
        rows.find((row) => at(row, 'measure') === measure),
        'judged',
      )
    expect(judged('price')).toBe('better')
    expect(judged('total_time')).toBe('no-verdict')
  })

  test('follow the schema, and the index explains every word that it allows', () => {
    const schema = read('/data/v1/schema.json')
    expect(faults(file(), schema)).toEqual([])
    const words = (...steps: (string | number)[]): unknown[] => [at(schema, '$defs', ...steps)].flat()
    const meanings = at(read('/data/v1/index.json'), 'meanings')
    const known = (group: string): string[] => Object.keys(at(meanings, group) ?? {})
    expect(known('measure_verdicts').toSorted()).toEqual(
      words('measure', 'properties', 'verdict', 'enum').map(String).toSorted(),
    )
    expect(known('check_verdicts').toSorted()).toEqual(['better', 'held', 'not asked', 'not proven', 'worse'])
  })

  test('count a job that goes from nothing to something as moved, and one with nothing on both sides as the same', () => {
    const wrong = seriesOf(TEST, undefined, 'toon').find(({ metric }) => metric === WRONG)
    expect(wrong?.sides.find(({ arm }) => arm === 'toon')?.jobs).toEqual({ better: 0, equal: 3, worse: 3 })
  })

  test('are never drawn as proven beside the reference', () => {
    const suite = suiteById('ai')!
    const [line] = groupOf(suite, caseOf(suite, TEST)!, 'jobs').sides[1]?.lines ?? []
    expect(line?.second).toMatchObject({ name: CLEAN, worse: true, verdict: 'not asked' })
    expect(shareDuel('en', [100, 98.5], line?.second?.verdict)).toMatchObject({ chance: true, unasked: true })
    expect(duel('en', { metric: TIME, better: 'lower' }, [40, 39], 'no data')).toMatchObject({
      unasked: true,
    })
  })
})
