import { describe, expect, test } from 'bun:test'
import type { Comparison, PerRight } from './model.ts'
import { parseCase } from './parse.ts'
import { perRightOf } from './per-right.ts'

const value: PerRight = {
  n: 16,
  dropped: 1,
  independent: 15,
  reference: 0.25,
  candidate: 0.2,
  change: -20,
  verdict: 'less per right result',
}

const comparison = (perRight: Comparison['perRight']): Comparison => ({
  arm: 'tool',
  against: 'plain',
  metrics: {},
  outcomes: [],
  groups: [],
  perRight,
})

describe('perRightOf', () => {
  describe('with both sides', () => {
    const block = perRightOf(comparison({ cost: value }))
    const [row] = block?.rows ?? []

    test('writes both values the same way and marks the better one', () => {
      expect(row?.values.en).toEqual(['$0.250', '$0.200'])
      expect(row?.marks).toEqual(['worse', 'better'])
    })

    test('signs the difference and names the verdict', () => {
      expect(row?.change?.en).toBe('-20.0%')
      expect(row?.verdict['pt-br']).toBe('menos por resultado certo')
    })

    test('counts the items left out', () => {
      expect(block?.dropped).toBe(1)
    })
  })

  describe('when the side takes more', () => {
    const [row] =
      perRightOf(comparison({ tokens: { ...value, change: 4.5, verdict: 'not proven' } }))?.rows ?? []

    test('writes one plus sign', () => {
      expect(row?.change?.en).toBe('+4.5%')
    })
  })

  describe('when a side has no right result', () => {
    const [row] =
      perRightOf(
        comparison({
          cost: { ...value, candidate: undefined, change: undefined, verdict: 'no right result' },
        }),
      )?.rows ?? []

    test('says so in place of a number', () => {
      expect(row?.values.en).toEqual(['$0.250', 'no right result'])
      expect(row?.marks).toBeUndefined()
      expect(row?.change).toBeUndefined()
    })
  })

  describe('when the result does not publish it', () => {
    test('gives nothing', () => {
      expect(perRightOf(comparison(undefined))).toBeUndefined()
    })
  })
})

describe('a published result', () => {
  const read = parseCase(
    {
      id: 'whole-jobs',
      comparisons: [
        {
          arm: 'tool',
          against: 'plain',
          thesis: 'less per job',
          metrics: {},
          state: 'no-data',
          per_right_result: {
            tokens: {
              n: 17,
              dropped: 0,
              independent: 17,
              reference: 1200,
              candidate: null,
              verdict: 'no right result',
            },
          },
        },
      ],
    },
    () => 'tool',
  )

  test('keeps a side without a right result empty', () => {
    const [row] = perRightOf(read?.comparisons[0])?.rows ?? []

    expect(row?.values.en).toEqual(['1,200', 'no right result'])
  })
})
