import { describe, expect, test } from 'bun:test'
import { excludedOf } from './excluded.ts'
import type { Answer } from './scorecard.ts'

const answer = (interval?: [number, number], more: Partial<Answer> = {}): Answer => ({
  main: 'price',
  change: 1,
  proven: false,
  failed: false,
  lost: false,
  ...(interval && { interval }),
  ...more,
})

describe('excludedOf', () => {
  test('names both ends of a narrow range', () => {
    expect(excludedOf(answer([-2.7, 1.8]))).toEqual({ less: 2.7, more: 1.8 })
  })

  test('names only the near end where the other one is far', () => {
    expect(excludedOf(answer([-27.4, 1.3]))).toEqual({ more: 1.3 })
    expect(excludedOf(answer([-7.5, -0.6]))).toEqual({ less: 7.5 })
  })

  test('says nothing where nothing small is ruled out', () => {
    expect(excludedOf(answer([-54.2, 27.6]))).toBeUndefined()
    expect(excludedOf(answer())).toBeUndefined()
  })

  test('says nothing beside a verdict, in a first part, or with too few examples', () => {
    expect(excludedOf(answer([1, 4], { proven: true }))).toBeUndefined()
    expect(excludedOf(answer([-2, 4], { spoiled: true }))).toBeUndefined()
    expect(excludedOf(answer([-2, 4], { early: { pairs: 1, of: 2 } }))).toBeUndefined()
    expect(excludedOf(answer([-2, 4], { few: true }))).toBeUndefined()
  })
})
