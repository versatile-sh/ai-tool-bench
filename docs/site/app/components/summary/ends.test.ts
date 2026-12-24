import { describe, expect, test } from 'bun:test'
import { endsOf } from './ends.ts'

const text = (id: string, change: number, lost = 0) => ({ id, change, lost })
const ids = (list: { id: string }[]): string[] => list.map(({ id }) => id)

describe('the tests that stand for all of a kind', () => {
  test('are the first one and the one that loses most', () => {
    const list = [text('clean', -30), text('short', -80, 0.2), text('gone', -60, 0.6), text('same', 0)]
    expect(ids(endsOf(list))).toEqual(['clean', 'gone'])
  })

  test('are the first one and the one that shortens least while nothing is lost', () => {
    const list = [text('a', -30), text('b', -20), text('c', 4), text('d', 0)]
    expect(ids(endsOf(list))).toEqual(['a', 'c'])
  })

  test('are all of them when there are no more than two', () => {
    expect(ids(endsOf([text('a', -30), text('b', -20, 0.5)]))).toEqual(['a', 'b'])
    expect(endsOf([])).toEqual([])
  })
})
