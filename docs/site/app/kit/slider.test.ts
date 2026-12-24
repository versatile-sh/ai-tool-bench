import { describe, expect, test } from 'bun:test'
import { framesOf, scrollTo } from './slider.ts'

const place = (x: number, width: number) => ({ x, y: 3, width, height: 36 })

describe('the pill of a slider', () => {
  test('starts where it last stood, as wide as it was, and ends on the chosen one', () => {
    expect(framesOf(place(3, 120), place(123, 60))).toEqual([
      { transform: 'translate(3px, 3px) scaleX(2)' },
      { transform: 'translate(123px, 3px) scaleX(1)' },
    ])
  })

  test('leaves the track where it is while the chosen one is seen', () => {
    expect(scrollTo(place(100, 80), 40, 300)).toBe(40)
  })

  test('brings a chosen one outside the track to its middle', () => {
    expect(scrollTo(place(500, 100), 0, 300)).toBe(400)
  })
})
