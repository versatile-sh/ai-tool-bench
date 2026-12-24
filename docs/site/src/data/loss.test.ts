import { describe, expect, test } from 'bun:test'
import { lossOf, shareLost } from './loss.ts'

describe('the size of a loss', () => {
  test('says nothing, almost nothing or some up to ten in a hundred', () => {
    expect([0, 0.0006, 0.0199, 0.02, 0.1].map((share) => lossOf(share).size)).toEqual([
      'none',
      'little',
      'little',
      'some',
      'some',
    ])
  })

  test('counts a larger loss as one in a few while that stays true, else in ten', () => {
    expect([0.101, 0.185, 0.246, 0.366, 0.4, 0.75].map(lossOf)).toEqual(
      [
        [1, 10],
        [1, 5],
        [1, 4],
        [1, 3],
        [4, 10],
        [8, 10],
      ].map(([part, of]) => ({ size: 'much', part: part!, of: of! })),
    )
  })

  test('says almost all when nearly nothing is left', () => {
    expect(lossOf(0.97).size).toBe('all')
  })

  test('is the share of what the side without the tool held', () => {
    expect(shareLost({ value: 1690, of: 1690 }, { value: 1671, of: 1690 })).toBeCloseTo(0.0112, 4)
    expect(shareLost({ value: 80 }, { value: 60 })).toBeCloseTo(0.25)
    expect(shareLost({ value: 50 }, { value: 60 })).toBe(0)
  })
})
