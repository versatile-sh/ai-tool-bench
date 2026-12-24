import { describe, expect, test } from 'bun:test'
import type { Comparison } from '../../../src/data/model.ts'
import { pairsOf } from './how.server.ts'

const compared = (total: number): Comparison => {
  const pass = { passed: total, total, pct: 100 }
  return {
    arm: 'tool',
    against: 'alone',
    metrics: {},
    outcomes: [{ name: 'right', reference: pass, candidate: pass, difference: 0, verdict: 'held' }],
    groups: [],
  }
}

const tested = (tool: string, total: number, first = false) => ({
  tool,
  first,
  comparisons: [compared(total)],
})

describe('the size of the tests with Claude', () => {
  test('goes from the smallest to the largest tool, each with its largest complete test', () => {
    expect(pairsOf([tested('a', 30), tested('a', 50), tested('b', 40)])).toEqual([40, 50])
  })

  test('leaves out what is still a first part', () => {
    expect(pairsOf([tested('a', 50), tested('a', 90, true), tested('b', 10, true)])).toEqual([50, 50])
  })

  test('is unknown without a complete test', () => {
    expect(pairsOf([tested('a', 10, true)])).toBeUndefined()
    expect(pairsOf([])).toBeUndefined()
  })
})
