import { describe, expect, test } from 'bun:test'
import { filledBy, placesAcross } from './scales.ts'
import { stripOf } from './summary/strip.ts'

const INVENTED = [400, -45, 19, 99]

describe('a chart with a job that cost 400% more', () => {
  test('keeps every dot of the strip of the summary inside it, and says where its ends are', () => {
    const strip = stripOf(INVENTED.map((change) => ({ change })))
    const places = strip?.dots.map(({ x }) => x) ?? []
    expect(places).toHaveLength(INVENTED.length)
    expect(places.every((x) => x >= 0 && x <= 100)).toBe(true)
    expect(strip?.ends[1]).toBeGreaterThanOrEqual(400)
  })

  test('keeps every dot of the job by job strip inside it, the largest one furthest out', () => {
    const places = placesAcross(INVENTED)
    expect(places.every((x) => x >= 0 && x <= 100)).toBe(true)
    expect(places[0]).toBe(Math.max(...places))
    expect(places[0]).toBeGreaterThan(places[3] ?? 100)
  })

  test('puts a job that went from nothing to something at the right edge, with the others in their place', () => {
    expect(placesAcross([undefined, -50, 0])).toEqual([98, 2, 50])
  })

  test('draws a text five times as long as the whole bar, and the original as a fifth of it', () => {
    const ends = [100, 500]
    expect(filledBy(500, ends)).toBe(1)
    expect(filledBy(100, ends)).toBe(0.2)
  })

  test('holds a size that passes both ends while the reader drags through it', () => {
    expect(filledBy(600, [100, 500])).toBe(1)
  })
})
