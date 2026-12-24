import { describe, expect, test } from 'bun:test'
import { firstPartOf, firstPartWords } from './first-part.ts'
import { parseCase } from './parse.ts'

const passes = { passed: 130, total: 135 }

const recorded = (provisional?: string) =>
  parseCase(
    {
      id: 'agent-sessions',
      harness: { provisional },
      comparisons: [
        {
          arm: 'tool',
          against: 'no-tool',
          state: 'saves-quality-held',
          outcomes: {
            'right and safe': { reference: passes, candidate: passes, verdict: 'held' },
          },
        },
      ],
    },
    () => 'tool',
  )

describe('first part of a recording', () => {
  describe('when the case says how many pairs it has', () => {
    test('reads both counts', () => {
      expect(firstPartOf('first part, 54 of 135 pairs')).toEqual({ pairs: 54, of: 135 })
    })

    test('says them in both languages', () => {
      const first = { pairs: 54, of: 135 }
      expect(firstPartWords('en', first)).toBe('first part, 54 of 135 pairs')
      expect(firstPartWords('pt-br', first)).toBe('primeira parte, 54 de 135 pares')
    })

    test('never says that the quality held', () => {
      const [comparison] = recorded('first part, 54 of 135 pairs')!.comparisons
      expect(comparison?.state).toBe('saves-quality-not-proven')
      expect(comparison?.outcomes[0]?.verdict).toBe('not proven')
    })
  })

  describe('when the case says nothing of the kind', () => {
    test('is not a first part', () => {
      expect(firstPartOf('Measured on a busy computer.')).toBeUndefined()
      expect(firstPartOf(undefined)).toBeUndefined()
    })

    test('leaves the verdict as measured', () => {
      const [comparison] = recorded()!.comparisons
      expect(comparison?.state).toBe('saves-quality-held')
      expect(comparison?.outcomes[0]?.verdict).toBe('held')
    })
  })
})
