import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { FIRST_CHECK } from '../../../src/data/answers.ts'
import { briefFor } from '../../../src/data/briefs.server.ts'
import { groupOf } from '../../../src/data/ledger.server.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import { SENTENCE } from '../../../src/machine/invented.ts'
import { trial } from '../../../src/machine/trial.ts'
import { suiteById } from '../../../src/suites.ts'
import { toolQuality } from './data.server.ts'

const TEST = 'work-esbuild-repo'
const RIGHT = 'right answer'
const PRICE = 'cost in dollars'

type Side = { arm: string; role: string; right: number; passed: number; price: number }

/** Invented: the readers refuse some of the changes that a program let pass. */
const SIDES: [Side, Side, Side] = [
  { arm: 'no-tool', role: 'baseline', right: 128, passed: 69, price: 1.3 },
  { arm: 'esbuild-command', role: 'candidate', right: 122, passed: 67, price: 1.2 },
  { arm: 'no-indent-command', role: 'control', right: 127, passed: 69, price: 1.3 },
]

const rate = (passed: number, total: number) => ({ passed, total, pct: (100 * passed) / total })

const qualityOf = ({ right, passed }: Side, first: boolean): Record<string, ReturnType<typeof rate>> => ({
  [RIGHT]: rate(right, 130),
  ...(first && { [FIRST_CHECK]: rate(passed, 70) }),
})

function pairOf(own: Side, base: Side, first: boolean) {
  const [before, after] = [qualityOf(base, first), qualityOf(own, first)]
  return {
    arm: own.arm,
    against: base.arm,
    state: 'saving-not-proven',
    metrics: {
      [PRICE]: {
        n: 13,
        dropped: 0,
        independent: 13,
        reference_total: base.price,
        candidate_total: own.price,
        total_change_pct: 100 * (own.price / base.price - 1),
        geomean_change_pct: 100 * (own.price / base.price - 1),
        ci95_pct: [-12, 3],
        better: 7,
        worse: 6,
        equal: 0,
        verdict: 'not proven',
      },
    },
    outcomes: Object.fromEntries(
      Object.entries(after).map(([name, candidate]) => [
        name,
        { reference: before[name], candidate, verdict: name === RIGHT ? 'not proven' : 'not asked' },
      ]),
    ),
  }
}

/** A recording of changes to code, with what the program alone said about them or without it. */
function recorded(first: boolean): Record<string, string> {
  const [base, ...others] = SIDES
  const result = {
    id: TEST,
    title: SENTENCE,
    question: SENTENCE,
    evidence: 'recorded',
    harness: {
      board: SENTENCE,
      model: 'claude-sonnet-5-6',
      quality: SENTENCE,
      runs: '9 to 10 per job and side, 384 sessions',
      measured_by_kind: 'this-bench',
    },
    arms: SIDES.map(({ arm, role }) => ({ name: arm, role })),
    metric_specs: [
      { name: PRICE },
      { name: RIGHT, yes_no: true },
      ...(first ? [{ name: FIRST_CHECK, yes_no: true }] : []),
    ],
    standings: SIDES.map((side) => ({
      arm: side.arm,
      role: side.role,
      quality: qualityOf(side, first),
      scores: { [PRICE]: { n: 13, total: side.price, mean: side.price / 13 } },
    })),
    comparisons: others.map((own) => pairOf(own, base, first)),
    items: [
      {
        id: 'minify-repo-qs',
        metrics: { [PRICE]: Object.fromEntries(SIDES.map(({ arm, price }) => [arm, price / 13])) },
        outcomes: { [RIGHT]: Object.fromEntries(SIDES.map(({ arm }) => [arm, { passed: 10, total: 10 }])) },
      },
    ],
  }
  return {
    [`results/${TEST}.json`]: JSON.stringify(result),
    [`cases/${TEST}/case.toml`]: `id = "${TEST}"\n[harness]\nmeasured_by_kind = "this-bench"\n`,
  }
}

const suite = suiteById('ai')!

const secondOf = (): (string | undefined)[] =>
  groupOf(suite, caseOf(suite, TEST)!, 'jobs').sides.map(({ lines }) => lines[0]?.second?.name)

describe('a test in which a change is right only when a program and two readers say so', () => {
  const folder = trial(recorded(true))
  beforeAll(folder.begin)
  afterAll(folder.end)

  test('shows beside the right answers what the program alone let pass', () => {
    expect(secondOf()).toEqual([FIRST_CHECK, FIRST_CHECK, FIRST_CHECK])
  })

  test('counts it apart on both sides', () => {
    const [check] = toolQuality('ai', 'esbuild') ?? []

    expect(check?.before).toMatchObject({ passed: 128, total: 130 })
    expect(check?.after).toMatchObject({ passed: 122, total: 130 })
    expect(check?.apart).toMatchObject([
      { name: FIRST_CHECK, before: { passed: 69, total: 70 }, after: { passed: 67, total: 70 } },
    ])
  })

  test('knows how often each job ran, where that was not the same for all', () => {
    const { sides } = groupOf(suite, caseOf(suite, TEST)!, 'jobs')
    expect(sides.map(({ runs }) => runs)).toEqual(SIDES.map(() => [9, 10]))
  })

  test('says that the readers read the changes too', () => {
    const how = briefFor(TEST)?.how

    expect(how?.en).toContain('two AI models read every answer and every change that passed.')
    expect(how?.['pt-br']).toContain('dois modelos de IA leram cada resposta e cada mudança que passou.')
  })
})

describe('a test in which a program alone decides about changes', () => {
  const folder = trial(recorded(false))
  beforeAll(folder.begin)
  afterAll(folder.end)

  test('counts nothing apart and says that the readers read the answers', () => {
    expect(secondOf()).toEqual([undefined, undefined, undefined])
    expect(toolQuality('ai', 'esbuild')?.[0]?.apart).toEqual([])
    expect(briefFor(TEST)?.how.en).toContain('two AI models read every answer.')
  })
})
