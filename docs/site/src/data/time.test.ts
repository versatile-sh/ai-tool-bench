import { describe, expect, test } from 'bun:test'
import { scoreOf } from '../../app/components/score/data.server.ts'
import { averageOf } from '../../app/components/score/job-cells.tsx'
import { judgementOf } from '../../app/components/score/words.ts'
import { evalList } from './evals.server.ts'
import type { Case, Verdict } from './model.ts'
import { isFilled, METRICS } from './scorecard.ts'
import { timeOf, TIMES } from './time.ts'

const caseWith = (wait: Verdict, total: Verdict): Pick<Case, 'comparisons' | 'metrics'> => ({
  metrics: [METRICS.total, METRICS.modelTime].map((name) => ({ name, yesNo: false, better: 'lower' })),
  comparisons: [
    {
      arm: 'tool',
      against: 'no-tool',
      metrics: {
        [METRICS.modelTime]: { n: 1, dropped: 0, verdict: wait },
        [METRICS.total]: { n: 1, dropped: 0, verdict: total },
      },
      outcomes: [],
      groups: [],
    },
  ],
})

const published = evalList().flatMap((meta) => {
  const score = scoreOf(meta)
  return score?.card.model ? [{ id: `${meta.tool}/${meta.id}`, score }] : []
})

describe('the time of a whole job', () => {
  test('is the wait for the model when the test asked about it', () => {
    expect(timeOf(caseWith('improves', 'no data'))?.id).toBe('wait')
    expect(timeOf(caseWith('not proven', 'not proven'))?.id).toBe('wait')
  })

  test('is the total time when only that one was asked', () => {
    expect(timeOf(caseWith('no data', 'worsens'))?.id).toBe('total')
  })

  test('is the wait when neither was asked', () => {
    expect(timeOf(caseWith('no data', 'no data'))?.id).toBe('wait')
  })

  test('is in every published test of whole jobs the one that was asked, where one was', () => {
    const unasked = published.flatMap(({ id, score }) => {
      const rows = score.card.rows.filter(isFilled)
      const times = TIMES.flatMap((time) => rows.filter((row) => row.id === time.id))
      const shown = times.find((row) => row.id === score.time)
      return shown?.unasked && times.some((row) => !row.unasked) ? [id] : []
    })
    expect(unasked).toEqual([])
  })
})

describe('a number that nobody asked about', () => {
  test('never says that it may be chance', () => {
    const row = { id: 'total', sides: [{ value: 10 }, { value: 8 }], mark: 'better', proven: false } as const
    expect(judgementOf('en', { ...row, sides: [...row.sides], unasked: true })).toBe('no verdict')
    expect(judgementOf('en', { ...row, sides: [...row.sides] })).toBe('may be chance')
  })

  test('and a proven change that is very small is not said to be chance', () => {
    const sides = [{ value: 1000 }, { value: 999 }] as const
    const row = { id: 'requests', sides: [...sides], mark: 'better', proven: true } as const
    expect(averageOf('en', 'requests', [{ ...row, sides: [...sides] }])?.sure).toBe(true)
  })
})
