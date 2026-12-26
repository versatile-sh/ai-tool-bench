import { describe, expect, test } from 'bun:test'
import type { Comparison, Quality, Verdict } from '../../../src/data/model.ts'
import type { Tone } from '../../../src/data/tone.ts'
import { shadeOf, waysOf, type Way } from './ways.ts'

const quality = (passed: number, verdict: Quality['verdict'] = 'held'): Quality => ({
  name: 'right answer',
  reference: { passed: 10, total: 10, pct: 100 },
  candidate: { passed, total: 10, pct: 10 * passed },
  difference: 10 * passed - 100,
  verdict,
})

/** A comparison of two ways: what ten jobs took with the second and with the first one. */
const pair = (
  arm: string,
  against: string,
  [before, after]: [number, number],
  verdict: Verdict,
  check = quality(10),
): Comparison => ({
  arm,
  against,
  metrics: {
    price: { n: 10, dropped: 0, verdict, referenceTotal: before, candidateTotal: after },
    wait: { n: 10, dropped: 0, verdict: 'not proven', referenceTotal: 90, candidateTotal: 80 },
  },
  outcomes: [check],
  groups: [],
})

const read = (comparisons: Comparison[], tones: Record<string, Tone> = {}) =>
  waysOf(
    { comparisons },
    {
      base: 'no-tool',
      tool: 'own',
      metric: 'price',
      time: 'wait',
      check: 'right answer',
      toneOf: (arm) => tones[arm] ?? 'none',
    },
  )

const winner = (...comparisons: Comparison[]) => read(comparisons).winner

const cheaper = (verdict: Quality['verdict']) =>
  read([pair('own', 'no-tool', [20, 10], 'improves', quality(4, verdict))], { own: 'good' }).list.find(
    ({ arm }) => arm === 'own',
  )

describe('the ways of one recording', () => {
  const both = [
    pair('own', 'no-tool', [20, 15], 'improves', quality(9)),
    pair('simple', 'no-tool', [20, 10], 'improves'),
    pair('own', 'simple', [10, 15], 'worsens'),
  ]

  test('stand with the one that takes least first, and nothing installed is 100', () => {
    const { list } = read(both, { own: 'good' })
    expect(list.map(({ arm, share, role }) => [arm, share, role])).toEqual([
      ['simple', 50, 'simpler'],
      ['own', 75, 'tool'],
      ['no-tool', 100, 'nothing'],
    ])
    expect(list.map(({ tone }) => tone)).toEqual(['none', 'good', undefined])
  })

  test('say for each one what a job takes, how many came out right and the wait', () => {
    const { list } = read(both)
    expect(list.find(({ arm }) => arm === 'own')).toMatchObject({
      each: 1.5,
      right: { passed: 9, total: 10 },
      wait: 8,
    })
    expect(list.find(({ arm }) => arm === 'no-tool')).toMatchObject({
      each: 2,
      right: { passed: 10, total: 10 },
      wait: 9,
    })
  })

  test('put a way with proven fewer right answers last, however cheap it is', () => {
    const { list } = read([
      pair('own', 'no-tool', [20, 15], 'improves'),
      pair('simple', 'no-tool', [20, 5], 'improves', quality(4, 'worse')),
    ])
    expect(list.map(({ arm }) => arm)).toEqual(['own', 'no-tool', 'simple'])
  })

  describe('that are cheaper', () => {
    test('have the colour that the page of the test gives them', () => {
      expect(cheaper('held')).toMatchObject({ tone: 'good' })
    })

    test('say how many fewer came out right only where that is proven', () => {
      expect(cheaper('worse')).toMatchObject({ fewer: 6 })
      expect([cheaper('held')?.fewer, cheaper('not proven')?.fewer]).toEqual([undefined, undefined])
    })
  })

  test('are empty while no jobs were counted', () => {
    expect(read([]).list).toEqual([])
  })
})

describe('what pays most', () => {
  test('is the first way when it is proven against each other one', () => {
    expect(
      winner(
        pair('own', 'no-tool', [20, 15], 'improves'),
        pair('simple', 'no-tool', [20, 10], 'improves'),
        pair('own', 'simple', [10, 15], 'worsens'),
      ),
    ).toBe('simple')
  })

  test('is nobody while the first two are not proven apart', () => {
    expect(
      winner(
        pair('own', 'no-tool', [20, 15], 'improves'),
        pair('simple', 'no-tool', [20, 16], 'improves'),
        pair('own', 'simple', [16, 15], 'not proven'),
      ),
    ).toBeUndefined()
  })

  test('is the way that beats nothing installed when each other one loses to it', () => {
    expect(
      winner(pair('own', 'no-tool', [20, 15], 'improves'), pair('simple', 'no-tool', [20, 24], 'worsens')),
    ).toBe('own')
    expect(
      winner(pair('own', 'no-tool', [20, 15], 'improves'), pair('simple', 'no-tool', [20, 24], 'not proven')),
    ).toBeUndefined()
  })

  test('is nobody when two ways were never compared', () => {
    expect(
      winner(pair('own', 'no-tool', [20, 15], 'improves'), pair('simple', 'no-tool', [20, 16], 'improves')),
    ).toBeUndefined()
  })

  test('is never a way with worse answers, nor one whose answers are not proven to be as good', () => {
    for (const verdict of ['worse', 'not proven'] as const)
      expect(winner(pair('own', 'no-tool', [20, 10], 'improves', quality(4, verdict)))).toBeUndefined()
  })

  test('is nothing installed when the tool is proven dearer, whatever an idle side did', () => {
    const idle = pair('does-nothing', 'no-tool', [20, 20.4], 'not proven')
    expect(winner(pair('own', 'no-tool', [20, 30], 'worsens'), idle)).toBe('no-tool')
    expect(winner(pair('own', 'no-tool', [20, 21], 'not proven'), idle)).toBeUndefined()
  })

  test('is a tool only when it beats the idle side as well', () => {
    const own = pair('own', 'no-tool', [20, 15], 'improves')
    const idle = pair('same-length', 'no-tool', [20, 20.4], 'not proven')
    expect(winner(own, idle)).toBeUndefined()
    expect(winner(own, idle, pair('own', 'same-length', [20.4, 15], 'improves'))).toBe('own')
  })
})

const way = (change: number, fewer?: number): Way => ({
  arm: 'one-sentence',
  role: 'simpler',
  share: 100 + change,
  change,
  tone: 'bad',
  each: 0.1,
  fewer,
})

describe('shadeOf', () => {
  test('is yellow for a way that costs less and got fewer right', () => {
    expect(shadeOf(way(-12, 9))).toBe('even')
  })

  test('is yellow for a way that costs less and leaves something out', () => {
    const missing = { en: 'link addresses', 'pt-br': 'endereços de link' }
    expect(shadeOf({ ...way(-12), tone: 'good', missing })).toBe('even')
  })

  test('keeps the colour of a way that costs more, or that lost nothing', () => {
    expect([shadeOf(way(3, 9)), shadeOf(way(-12))]).toEqual(['bad', 'bad'])
  })
})
