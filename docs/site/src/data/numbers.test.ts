import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { jobRows, numbersOf, shared } from './numbers.server.ts'
import { percentile, spreadOf } from './spread.ts'
import { suiteData } from './store.server.ts'

describe('percentile', () => {
  test('draws a straight line between the two nearest values, as the engine does', () => {
    const sorted = [5, 6, 7, 8, 9, 10]
    expect([0.25, 0.75, 0.9, 1].map((share) => percentile(sorted, share))).toEqual([6.25, 8.75, 9.5, 10])
  })

  test('gives nothing for no values', () => {
    expect(spreadOf([])).toBeUndefined()
  })
})

describe('the numbers of an eval', () => {
  for (const entry of suites.flatMap((suite) => suiteData(suite).cases)) {
    describe(entry.id, () => {
      const numbers = numbersOf(entry.id)

      test('cover every measure of the case', () => {
        const named = entry.metrics.filter((metric) => !metric.yesNo).map((metric) => metric.name)
        const held = named.filter((name) => entry.standings.some((standing) => standing.scores[name]?.n))
        expect(numbers?.measures.map((measure) => measure.metric)).toEqual(expect.arrayContaining(held))
      })

      test('agree with the count, total and median that the engine wrote', () => {
        for (const measure of numbers?.measures ?? [])
          for (const side of measure.sides) {
            const stored = entry.standings.find((s) => s.arm === side.arm)?.scores[measure.metric]
            if (!stored || !side.spread) continue
            const values = shared(entry, measure.metric).flatMap(
              (item) => item.metrics[measure.metric]?.[side.arm] ?? [],
            )
            const own = spreadOf(values)
            expect(own?.n).toBe(stored.n)
            expect(own?.total).toBeCloseTo(stored.total, 2)
            expect(own?.median).toBeCloseTo(stored.median, 2)
          }
      })

      test('has one row per item for a chart', () => {
        expect(jobRows(entry.id, numbers?.measures[0]?.metric)).toHaveLength(entry.items.length)
      })
    })
  }
})
