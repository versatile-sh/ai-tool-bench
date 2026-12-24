import { describe, expect, test } from 'bun:test'
import { joinedOf } from './weighted.server.ts'

const WEIGHTS = 'const (\n\tquality = 0.5\n\tprice   = 0.3\n\ttime    = 0.2\n)\n'

describe('joinedOf', () => {
  describe('when a comparison has no joined number', () => {
    test('has nothing to show', () => {
      expect(joinedOf(undefined, WEIGHTS)).toBeUndefined()
    })
  })

  describe('when the engine gives one', () => {
    test('comes with its three weights', () => {
      const joined = joinedOf({ change: -13.2, interval: [-19.8, -7.7], price: -24.5 }, WEIGHTS)

      expect(joined?.parts.map((part) => part.weight)).toEqual([50, 30, 20])
    })

    test('says why there is no number', () => {
      expect(joinedOf({ withheld: 'loses quality' }, WEIGHTS)?.withheld?.en).toContain('the work gets worse')
    })
  })

  describe('when the weights cannot be read', () => {
    test('is not shown at all', () => {
      expect(joinedOf({ change: -13.2 }, 'const Quality = "quality"')).toBeUndefined()
    })
  })
})
