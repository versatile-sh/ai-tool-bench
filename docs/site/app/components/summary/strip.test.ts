import { describe, expect, test } from 'bun:test'
import { extremes, stripOf } from './strip.ts'

const at = (changes: number[], typical?: number) =>
  stripOf(
    changes.map((change) => ({ change })),
    typical,
  )

const job = (name: string, change: number) => ({ name: { en: name, 'pt-br': name }, change })

describe('the strip of the jobs', () => {
  test('has one dot for each job', () => {
    expect(at([-30, -10, 0, 5, 5, 60])?.dots).toHaveLength(6)
  })

  test('puts cheaper jobs left of the middle and dearer ones right of it', () => {
    const { dots = [] } = at([-30, 0, 45]) ?? {}
    expect(dots.map(({ x }) => Math.sign(x - 50))).toEqual([-1, 0, 1])
  })

  test('puts half the price as far away as twice the price', () => {
    const { dots: [less, more] = [] } = at([-50, 100]) ?? {}
    expect(50 - (less?.x ?? 0)).toBeCloseTo((more?.x ?? 0) - 50)
  })

  test('stacks jobs of the same change', () => {
    const strip = at([10, 10, 10])
    expect(strip?.dots.map(({ row }) => row)).toEqual([0, 1, 2])
    expect(strip?.tallest).toBe(3)
  })

  test('keeps every dot and the typical job on the strip', () => {
    const strip = at([-99.9, 900], 2000)
    for (const { x } of strip?.dots ?? []) {
      expect(x).toBeGreaterThanOrEqual(0)
      expect(x).toBeLessThanOrEqual(100)
    }
    expect(strip?.typical).toBeLessThanOrEqual(100)
  })

  test('is not there without a job', () => {
    expect(at([])).toBeUndefined()
  })
})

describe('the best and the worst job', () => {
  test('are the two ends of the strip', () => {
    const [best, worst] = extremes([job('a', 4), job('b', -20), job('c', 31)]) ?? []
    expect([best?.name.en, worst?.name.en]).toEqual(['b', 'c'])
  })

  test('are not named for a single job', () => {
    expect(extremes([job('a', 4)])).toBeUndefined()
  })
})
