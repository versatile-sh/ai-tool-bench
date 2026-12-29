import { describe, expect, test } from 'bun:test'
import { startPrices } from './choices.server.ts'
import { readStartPrices } from './start-prices.ts'

const price = (total: number, low: number, high: number) => ({
  total_change_pct: total,
  ci95_pct: [low, high],
})

const START = {
  test: 'small-start',
  side: 'gentle',
  jobs: 40,
  projects: 10,
  alone: price(-20, -24, -16),
  right_after_another: price(-10, -14, -6),
  start_in_the_cache: { ...price(-5, -9, -1), calculated: true },
}

describe('the prices of the smaller starts', () => {
  test('keep each price with its range, and which of them is calculated', () => {
    expect(readStartPrices([START])).toEqual([
      {
        test: 'small-start',
        side: 'gentle',
        jobs: 40,
        projects: 10,
        alone: { change: -20, range: [-24, -16] },
        soon: { change: -10, range: [-14, -6] },
        stored: { change: -5, range: [-9, -1], calculated: true },
      },
    ])
  })

  test('leave out a start that lacks one of its prices', () => {
    expect(readStartPrices([{ ...START, alone: undefined }])).toEqual([])
    expect(readStartPrices([{ ...START, alone: { total_change_pct: -20 } }])).toEqual([])
    expect(readStartPrices(undefined)).toEqual([])
  })

  test('are published for both starts of the first test and the one that was tested again', () => {
    expect(startPrices().map(({ test: name, side }) => `${name} ${side}`)).toEqual([
      'small-start gentle',
      'small-start four-tools',
      'small-start-again gentle',
    ])
  })
})
