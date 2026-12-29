import { describe, expect, test } from 'bun:test'
import { partsOfTools, standsApart } from './per-tool.ts'

const SIDES = ['no-tool', 'does-nothing', 'rtk', 'caveman', 'one-sentence']
const ROLES = ['baseline', 'control', 'candidate', 'candidate', 'control']

const bySide = Object.fromEntries(SIDES.map((side, at) => [side, at + 1]))

const recorded = {
  id: 'agent-sessions',
  limits:
    'Two jobs. Some sessions ended in an error: does-nothing 1, rtk 2, caveman 3. In others the check did not finish: caveman 4.',
  arms: SIDES.map((name, at) => ({ name, role: ROLES[at] })),
  standings: SIDES.map((arm) => ({ arm })),
  comparisons: ['does-nothing', 'rtk', 'caveman'].map((arm) => ({ arm, against: 'no-tool' })),
  items: [
    {
      id: 'fix-chi',
      metrics: { steps: bySide },
      means: { steps: bySide },
      outcomes: { safe: bySide },
      runs: { labels: ['1'], values: { steps: bySide } },
    },
  ],
}

describe('partsOfTools', () => {
  describe('when one run holds two tools', () => {
    const [rtk, caveman] = partsOfTools(recorded, ['rtk', 'caveman', 'ponytail'])

    test('gives each tool a result with its own side and the controls', () => {
      expect(rtk).toMatchObject({
        tool: 'rtk',
        arms: [{ name: 'no-tool' }, { name: 'does-nothing' }, { name: 'rtk' }, { name: 'one-sentence' }],
        comparisons: [{ arm: 'does-nothing' }, { arm: 'rtk' }],
      })
      expect(caveman).toMatchObject({ tool: 'caveman' })
    })

    test('never names one tool in the result of another', () => {
      expect(JSON.stringify(rtk)).not.toContain('caveman')
      expect(JSON.stringify(caveman)).not.toContain('rtk')
    })

    test('keeps the names of the runs of a job', () => {
      expect(rtk).toMatchObject({ items: [{ runs: { labels: ['1'], values: { steps: { rtk: 3 } } } }] })
    })

    test('leaves a sentence out that is about another tool only', () => {
      const badge = 'Each session is new, so caveman offers its badge every time.'
      const both = partsOfTools({ ...recorded, limits: `Two jobs. ${badge}` }, ['caveman', 'rtk'])

      expect(both).toMatchObject([{ limits: 'Two jobs.' }, { limits: `Two jobs. ${badge}` }])
    })

    test('keeps only its own sides in the lists of the limits', () => {
      expect(rtk).toMatchObject({
        limits: 'Two jobs. Some sessions ended in an error: does-nothing 1, rtk 2.',
      })
    })
  })

  describe('when a sentence of the limits has a number with a point after a colon', () => {
    test('keeps the sentence whole', () => {
      const limits = 'Two jobs. Each session offers a badge: about 0.7% of the price of an average one.'

      const [rtk] = partsOfTools({ ...recorded, limits }, ['rtk', 'caveman', 'ponytail'])

      expect(rtk).toMatchObject({ limits })
    })
  })

  describe('when a sentence of the limits has a path with the name of another side', () => {
    test('keeps the sentence', () => {
      const limits = 'Two jobs. One of two parts: sessions/caveman/README.md decides.'

      const [rtk] = partsOfTools({ ...recorded, limits }, ['rtk', 'caveman', 'ponytail'])

      expect(rtk).toMatchObject({ limits })
    })
  })

  describe('when the candidates are one tool', () => {
    test('returns the result as it is', () => {
      expect(partsOfTools(recorded, ['rtk'])).toEqual([recorded])
    })
  })
})

describe('a main tool that was compared with a guest', () => {
  const parts = partsOfTools(recorded, ['rtk', 'caveman'], ['caveman'])

  test('keeps its own result whole, and the guest gets one of its own', () => {
    expect(parts).toHaveLength(2)
    expect(parts[0]).toEqual(recorded)
    expect(parts[1]).toMatchObject({
      tool: 'caveman',
      arms: [{ name: 'no-tool' }, { name: 'does-nothing' }, { name: 'caveman' }, { name: 'one-sentence' }],
    })
    expect(JSON.stringify(parts[1])).not.toContain('rtk')
  })
})

describe('standsApart', () => {
  test('is true only for a result that says why it counts nowhere', () => {
    const why = 'The sessions of this test are counted in work-toon.'
    expect([{ apart: why }, { apart: '' }, recorded, null].map(standsApart)).toEqual([
      true,
      false,
      false,
      false,
    ])
  })
})
