import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { amounts, duel, shareDuel, STATS, statDuels } from './duel.ts'
import { numbersOf } from './numbers.server.ts'
import { suiteData } from './store.server.ts'

const cost = { metric: 'cost in dollars', better: 'lower' } as const
const time = { metric: 'time in ms', better: 'lower' } as const
const steps = { metric: 'steps', better: 'lower' } as const

const decimalsOf = (text: string): number => /\.(\d+)/.exec(text)?.[1]?.length ?? 0

describe('a size of memory', () => {
  test('is read in the largest unit that fits', () => {
    const memory = 'peak memory in KiB'

    expect(amounts('en', memory, [8858656, 2009788])).toEqual(['8.4 GiB', '1.9 GiB'])
    expect(amounts('pt-br', memory, [135810, 115266])).toEqual(['133 MiB', '113 MiB'])
    expect(amounts('en', memory, [900, 512])).toEqual(['900 KiB', '512 KiB'])
  })

  test('gets a second decimal when one side is below one, so that the two still show their factor', () => {
    expect(amounts('en', 'peak memory in KiB', [4429328, 1004894])).toEqual(['4.22 GiB', '0.96 GiB'])
  })
})

describe('two values side by side', () => {
  describe('when lower is better', () => {
    test('marks the lower one and says how much more the other is', () => {
      const result = duel('en', cost, [1, 1.2], 'worsens')

      expect(result.marks).toEqual(['better', 'worse'])
      expect(result.note).toBe('+20.0%')
      expect(result.chance).toBe(false)
    })
  })

  describe('when the second value wins', () => {
    test('measures the first one against it', () => {
      const result = duel('en', cost, [2, 1.6], 'improves')

      expect(result.marks).toEqual(['worse', 'better'])
      expect(result.note).toBe('+25.0%')
    })
  })

  describe('when the data do not prove the difference', () => {
    test('says it may be chance', () => {
      expect(duel('en', cost, [1, 1.2], 'not proven').chance).toBe(true)
    })

    test('does not borrow a proof that points the other way', () => {
      expect(duel('en', cost, [1, 1.2], 'improves').chance).toBe(true)
    })
  })

  describe('when both read the same', () => {
    test('says equal and picks no winner', () => {
      const result = duel('pt-br', steps, [5, 5], 'no change')

      expect(result.marks).toEqual(['equal', 'equal'])
      expect(result.note).toBe('igual')
      expect(result.chance).toBe(false)
    })
  })

  describe('when the better value is zero', () => {
    test('gives the difference itself, since no per cent exists', () => {
      const result = duel('en', cost, [0, 0.25])

      expect(result.gap).toBeUndefined()
      expect(result.note).toBe('+$0.250')
    })
  })
})

describe('the values of one column', () => {
  test('have the same decimals, enough to tell them apart', () => {
    expect(amounts('en', 'cost in dollars', [0.358626, 0.352495])).toEqual(['$0.359', '$0.352'])
    expect(amounts('en', 'steps', [5, 5.2])).toEqual(['5.0', '5.2'])
  })

  test('show no more places than the data hold', () => {
    expect(amounts('en', 'cost in dollars', [0.0038, 0.005])).toEqual(['$0.0038', '$0.0050'])
  })

  test('use one unit of time', () => {
    expect(amounts('en', time.metric, [900, 1200])).toEqual(['0.9 s', '1.2 s'])
    expect(amounts('en', time.metric, [54900, 48500])).toEqual(['54.9 s', '48.5 s'])
  })

  test('follow the language of the page', () => {
    expect(amounts('pt-br', 'cost in dollars', [1.5, 2])).toEqual(['US$ 1,50', 'US$ 2,00'])
  })
})

describe('two shares of work done', () => {
  test('differ in points, and the higher one is better', () => {
    const result = shareDuel('en', [100, 88], 'worse')

    expect(result.marks).toEqual(['better', 'worse'])
    expect(result.note).toBe('-12 points')
    expect(result.chance).toBe(false)
  })

  test('may differ by chance when the check does not say worse', () => {
    expect(shareDuel('pt-br', [90, 80], 'not proven').chance).toBe(true)
  })
})

describe('every measure of every published case', () => {
  const measures = suites
    .flatMap((suite) => suiteData(suite).cases)
    .flatMap((entry) => numbersOf(entry.id)?.measures ?? [])

  test('compares each statistic of each side with the reference, with the same decimals', () => {
    const uneven = measures.flatMap((measure) =>
      measure.sides.slice(1).flatMap((side) => {
        const duels = statDuels('en', measure, side)
        return STATS.filter((stat) => {
          const texts = duels[stat]?.texts
          return Boolean(texts) && decimalsOf(texts?.[0] ?? '') !== decimalsOf(texts?.[1] ?? '')
        }).map((stat) => `${measure.metric} ${side.arm} ${stat}`)
      }),
    )

    expect(measures.length).toBeGreaterThan(0)
    expect(uneven).toEqual([])
  })
})
