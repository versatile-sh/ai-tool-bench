import { describe, expect, test } from 'bun:test'
import type { FirstPart } from './first-part.ts'
import {
  answerOf,
  conflictOf,
  isFilled,
  MEASURE_IDS,
  METRICS,
  scorecard,
  stretches,
  withDoubt,
  type Compared,
  type Measured,
} from './scorecard.ts'
import { toneOf } from './tone.ts'

type Means = Partial<Record<string, [number, number]>>

const measured = (
  means: Means,
  {
    model = false,
    compared = {},
    checks = {},
  }: {
    model?: boolean
    compared?: Record<string, Compared>
    checks?: Pick<Measured, 'right' | 'factsRead' | 'factsAnswer' | 'mistakes' | 'absent'>
  } = {},
): Measured => ({
  ...checks,
  model,
  mean: (metric, side) => means[metric]?.[side],
  compared: (metric) => compared[metric],
})

const kept = (own: number): Measured['factsRead'] => ({
  sides: [
    { passed: 2333, total: 2333, pct: 100 },
    { passed: own, total: 2333, pct: (100 * own) / 2333 },
  ],
  verdict: own < 2333 ? 'worse' : 'held',
})

const facts = (own: number): Measured['factsRead'] => ({
  sides: [
    { passed: 10, total: 10, pct: 100 },
    { passed: own, total: 10, pct: 10 * own },
  ],
  verdict: own < 10 ? 'worse' : 'held',
})

const esbuild = (compared: Compared = { verdict: 'improves', typical: -49.5 }) =>
  scorecard(
    measured(
      { [METRICS.text]: [1815.9, 1277] },
      { compared: { [METRICS.text]: compared }, checks: { factsRead: kept(1758) } },
    ),
  )

describe('scorecard', () => {
  test('has the ten measures in one order whatever was measured', () => {
    expect(esbuild().rows.map((row) => row.id)).toEqual([...MEASURE_IDS])
  })

  describe('without a model', () => {
    test('says that no model ran for every measure it cannot have', () => {
      const empty = esbuild().rows.filter((row) => !('sides' in row))
      expect(empty.map((row) => 'why' in row && row.why)).toEqual(Array(10).fill('no model'))
    })

    test('keeps the facts in what was read and has none in an answer', () => {
      const [, read, answered] = esbuild().rows
      expect(read).toMatchObject({ id: 'factsRead', mark: 'worse' })
      expect(answered).toMatchObject({ id: 'factsAnswer', why: 'no model' })
    })

    test('folds the empty measures that stand together into one row', () => {
      expect(stretches(esbuild().rows).map((row) => ('ids' in row ? row.ids.length : row.id))).toEqual([
        1,
        'factsRead',
        7,
        'read',
        2,
      ])
    })

    test('has no stages', () => {
      expect(esbuild().stages).toBeUndefined()
    })
  })

  describe('with a model', () => {
    const phases = {
      'time waiting for the first token in ms': [1000, 900],
      [METRICS.thinking]: [4000, 2000],
      [METRICS.writing]: [3000, 2500],
      'time in tools in ms': [2000, 1500],
    } satisfies Means

    test('keeps the two parts of the facts apart, with the wrong statements beside the answer', () => {
      const card = scorecard(
        measured(
          {},
          { model: true, checks: { factsRead: facts(8), factsAnswer: facts(9), mistakes: [0, 2] } },
        ),
      )
      expect(card.rows.slice(1, 3)).toMatchObject([
        { id: 'factsRead', sides: [{ value: 10 }, { value: 8 }] },
        { id: 'factsAnswer', sides: [{ part: 0 }, { value: 9, part: 2 }] },
      ])
    })

    test('says that a part of the facts does not apply when the recording has none for the job', () => {
      const card = scorecard(measured({}, { model: true, checks: { absent: ['factsAnswer'] } }))
      expect(card.rows.slice(1, 3)).toMatchObject([{ why: 'not recorded' }, { why: 'not applicable' }])
    })

    test('counts reasoning calls inside all requests', () => {
      const card = scorecard(
        measured({ [METRICS.thinkingCalls]: [5, 3], [METRICS.requests]: [7, 9] }, { model: true }),
      )
      const row = card.rows.find((one) => one.id === 'thinkingCalls')
      expect(row).toMatchObject({
        sides: [
          { value: 5, of: 7 },
          { value: 3, of: 9 },
        ],
        mark: 'better',
      })
    })

    test('reads the tokens that came from the cache as a part of the tokens read', () => {
      const card = scorecard(
        measured({ [METRICS.fresh]: [100, 100], [METRICS.cached]: [900, 300] }, { model: true }),
      )
      const row = card.rows.find((one) => one.id === 'read')
      expect(row).toMatchObject({
        sides: [
          { value: 1000, part: 90 },
          { value: 400, part: 75 },
        ],
      })
    })

    test('gives the stages of both sides when every stage was recorded', () => {
      expect(scorecard(measured(phases, { model: true })).stages?.[1]).toEqual({
        waiting: 900,
        working: 4500,
        reasoning: 2000,
        tools: 1500,
        rest: 0,
      })
    })

    test('takes the model at work as one part where a newer result has it, with its bound', () => {
      const newer = {
        'time waiting for the first token in ms': [1000, 900],
        [METRICS.working]: [6000, 5000],
        'time in tools in ms': [2000, 1500],
      } satisfies Means
      const card = scorecard({
        ...measured(newer, { model: true }),
        atMost: (side) => [4000, 3000][side],
      })

      expect(card.stages?.[1]).toEqual({ waiting: 900, working: 5000, reasoning: 3000, tools: 1500, rest: 0 })
    })

    test('says that the computer was busy when a round lost its times and no total is left', () => {
      const card = scorecard({ ...measured({}, { model: true }), busy: true })

      expect(card.rows.find((row) => row.id === 'total')).toMatchObject({ why: 'busy' })
    })

    test('says that the computer was busy when only the model waiting time was kept', () => {
      const card = scorecard(measured({ [METRICS.modelTime]: [9000, 8000] }, { model: true }))
      expect(card.rows.find((row) => row.id === 'total')).toMatchObject({ why: 'busy' })
    })
  })
})

describe('answer', () => {
  test('takes its number from the two totals on the screen', () => {
    expect(answerOf(esbuild())?.change).toBeCloseTo(-29.68, 2)
  })

  test('says when a text got shorter and lost something', () => {
    expect(answerOf(esbuild())).toMatchObject({ proven: true, failed: false, lost: true, doubt: true })
  })

  test('is not proven when the verdict does not say that it saves', () => {
    expect(answerOf(esbuild({ verdict: 'not proven', typical: -5 }))).toMatchObject({
      proven: false,
      conflict: 'verdict',
    })
  })

  test('is not proven when the typical change goes the other way', () => {
    expect(answerOf(esbuild({ verdict: 'improves', typical: 3 }))).toMatchObject({
      proven: false,
      conflict: 'direction',
    })
  })

  test('says how many items stayed as they were when they are many', () => {
    expect(answerOf(esbuild({ verdict: 'improves', same: 18, of: 31 }))?.unchanged).toEqual({
      count: 18,
      of: 31,
    })
    expect(answerOf(esbuild({ verdict: 'improves', same: 1, of: 31 }))?.unchanged).toBeUndefined()
  })
})

const jobs = (verdict: NonNullable<Measured['right']>['verdict']) => {
  const right: Measured['right'] = {
    sides: [
      { passed: 9, total: 10, pct: 90 },
      { passed: 8, total: 10, pct: 80 },
    ],
    verdict,
  }
  return scorecard(
    measured(
      { [METRICS.price]: [0.4, 0.3] },
      { model: true, compared: { [METRICS.price]: { verdict: 'improves' } }, checks: { right } },
    ),
  )
}

const marked = (card: ReturnType<typeof scorecard>) =>
  withDoubt(card).rows.flatMap((row) => (isFilled(row) && row.doubt ? [row.id] : []))

describe('a gain beside a quality that is not held', () => {
  const early: FirstPart = { pairs: 3, of: 10 }

  test('is in doubt when something is lost or nothing is proven of it', () => {
    expect(answerOf(jobs('worse'))?.doubt).toBe(true)
    expect(answerOf(jobs('not proven'))?.doubt).toBe(true)
    expect(answerOf(esbuild())?.doubt).toBe(true)
  })

  test('is in doubt while only a first part is recorded', () => {
    expect(answerOf(jobs('held'), undefined, early)?.doubt).toBe(true)
  })

  test('is a plain gain when the quality is held', () => {
    expect(answerOf(jobs('held'))?.doubt).toBeUndefined()
    expect(answerOf(jobs('better'))?.doubt).toBeUndefined()
  })

  test('is marked on the measures too, and never on the quality itself', () => {
    expect(marked(jobs('not proven'))).toEqual(['price'])
    expect(marked(jobs('held'))).toEqual([])
  })
})

describe('a simpler way', () => {
  const simpler = { name: { en: 'Removes JSON spacing', 'pt-br': 'Tira espaços do JSON' }, more: false }

  test('turns a clean yes into a catch and is named in the answer', () => {
    const card = scorecard(
      measured(
        { [METRICS.text]: [100, 80] },
        { compared: { [METRICS.text]: { verdict: 'improves' } }, checks: { factsRead: kept(2333) } },
      ),
    )
    expect(toneOf(answerOf(card))).toEqual({ tone: 'good', catch: false })
    expect(toneOf(answerOf(card, simpler))).toEqual({ tone: 'good', catch: true })
    expect(answerOf(card, simpler)).toMatchObject({ simpler })
  })
})

describe('conflict', () => {
  test('is none when the numbers, the typical change and the verdict agree', () => {
    expect(conflictOf(-29.7, { verdict: 'improves', typical: -49.5 })).toBeUndefined()
    expect(conflictOf(12, { verdict: 'worsens', typical: 8 })).toBeUndefined()
  })

  test('is a direction when the numbers go down and the typical item goes up', () => {
    expect(conflictOf(-10, { verdict: 'worsens', typical: 4 })).toBe('direction')
    expect(conflictOf(10, { verdict: 'not proven', typical: -4 })).toBe('direction')
  })

  test('is a verdict when only one of the two says that it saves', () => {
    expect(conflictOf(-10, { verdict: 'no change', typical: 0 })).toBe('verdict')
    expect(conflictOf(10, { verdict: 'improves', typical: 0 })).toBe('verdict')
    expect(conflictOf(10, { verdict: 'not proven', typical: 4 })).toBeUndefined()
  })
})

const priced = (verdict: Compared['verdict']) =>
  scorecard(
    measured(
      { [METRICS.price]: [0.163, 0.123] },
      { model: true, compared: { [METRICS.price]: { verdict, typical: -24 } } },
    ),
  )

describe('the answer of a first part', () => {
  describe('when the saving is proven', () => {
    test('has a catch, because the quality is not proven yet', () => {
      const answer = answerOf(priced('improves'), undefined, { pairs: 41, of: 144 })
      expect(toneOf(answer)).toEqual({ tone: 'good', catch: true })
      expect(answer?.waiting).toBe(true)
    })
  })

  describe('when the saving is not proven', () => {
    test('is not proven', () => {
      const answer = answerOf(priced('not proven'), undefined, { pairs: 41, of: 144 })
      expect(toneOf(answer).tone).toBe('even')
      expect(answer?.waiting).toBeUndefined()
    })
  })

  describe('when the recording is whole', () => {
    test('has a catch while the quality is not proven', () => {
      expect(toneOf(answerOf(priced('improves')))).toEqual({ tone: 'good', catch: true })
    })
  })
})
