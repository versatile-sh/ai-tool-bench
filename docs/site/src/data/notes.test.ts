import { describe, expect, test } from 'bun:test'
import { evalList } from './evals.server.ts'
import type { Case } from './model.ts'
import { notesOf } from './notes.ts'
import { parseCase } from './parse.ts'

const WHY = 'The tool starts nothing with the session.'

const entry = (drift?: number, verdict = 'not proven'): Case =>
  parseCase(
    {
      id: 'fixture',
      arms: [
        { name: 'no-tool', role: 'baseline', why: WHY },
        { name: 'does-nothing', role: 'control' },
      ],
      comparisons:
        drift === undefined
          ? []
          : [
              {
                arm: 'does-nothing',
                against: 'no-tool',
                metrics: { 'cost in dollars': { geomean_change_pct: drift, verdict } },
              },
            ],
    },
    () => 'tool',
  )!

describe('notesOf', () => {
  describe('with a side that does nothing', () => {
    test('says how far it drifted from no tool, in both languages', () => {
      expect(notesOf(entry(-3.2)).idle?.en).toContain('3.2% cheaper than no tool')
      expect(notesOf(entry(4)).idle?.['pt-br']).toContain('4% maior')
    })

    test('says what its text costs once that is proven, in both languages', () => {
      expect(notesOf(entry(3.1, 'worsens')).idle?.en).toContain('3.1% more expensive than no tool')
      expect(notesOf(entry(3.1, 'worsens')).idle?.['pt-br']).toContain('3,1% mais cara')
      expect(notesOf(entry(3.1)).idle?.en).toContain('drift apart by themselves')
    })

    test('says nothing about drift when no cost was compared', () => {
      expect(notesOf(entry()).idle).toBeUndefined()
    })
  })

  test('gives the reason that the case states for its reference', () => {
    expect(notesOf(entry()).reference?.en).toBe(WHY)
  })
})

const published = evalList()

describe('the reason for the reference of a published eval', () => {
  test('is written in both languages', () => {
    const untranslated = published.filter(
      ({ notes }) => notes.reference && notes.reference['pt-br'] === notes.reference.en,
    )

    expect(untranslated.map(({ id }) => id)).toEqual([])
  })
})
