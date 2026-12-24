import { describe, expect, test } from 'bun:test'
import { gaugeAt, gaugeFile } from './gauge.ts'

const angles = Array.from({ length: 23 }, (_, index) => 45 + index * 5)
const inks = { person: '#fff', needle: '#f60', quiet: '#444', ground: '#000' }

const distance = ([x, y]: readonly [number, number], [a, b]: readonly [number, number]) =>
  Math.hypot(x - a, y - b)

describe('the gauge', () => {
  describe('at every angle of the needle', () => {
    test('keeps both feet on the ground', () => {
      const heights = new Set(angles.flatMap((angle) => gaugeAt(angle).feet.map(([, y]) => y)))
      expect(heights.size).toBe(1)
    })

    test('keeps both hands at the same place of the needle', () => {
      const [first] = angles.map((angle) => gaugeAt(angle))
      if (!first) throw new Error('no drawing')
      for (const angle of angles) {
        const { hands, centre } = gaugeAt(angle)
        hands.forEach((hand, index) =>
          expect(distance(hand, centre)).toBeCloseTo(distance(first.hands[index] ?? hand, first.centre), 6),
        )
      }
    })

    test('keeps the person inside the picture', () => {
      for (const angle of angles) {
        const { head, feet } = gaugeAt(angle)
        expect(Math.min(head[0], ...feet.map(([x]) => x))).toBeGreaterThan(0)
        expect(head[1]).toBeGreaterThan(6)
      }
    })
  })

  test('marks the ticks behind the needle and no other', () => {
    expect(gaugeAt(68).ticks.map(({ passed }) => passed)).toEqual([
      ...Array.from({ length: 5 }, () => true),
      ...Array.from({ length: 8 }, () => false),
    ])
  })

  test('writes a file with the inks that it gets', () => {
    const file = gaugeFile(68, inks)
    expect(file.startsWith('<svg xmlns="http://www.w3.org/2000/svg"')).toBe(true)
    expect(new Set(file.match(/#[0-9a-f]{3}/g))).toEqual(new Set(Object.values(inks)))
  })
})
