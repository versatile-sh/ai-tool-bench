import { describe, expect, test } from 'bun:test'
import type { Answer } from '../../../src/data/scorecard.ts'
import { headlineOf, sentenceOf, stateOf } from './words.ts'

const early = { pairs: 41, of: 144 }

const answer = (part: Partial<Answer>): Answer => ({
  pays: 'unproven',
  main: 'price',
  change: 2,
  proven: false,
  failed: false,
  lost: false,
  ...part,
})

describe('headlineOf', () => {
  describe('when a first part proves nothing', () => {
    test('says that no saving is clear so far, in the colour of no answer', () => {
      expect(headlineOf(answer({ early })).en).toBe('No clear saving so far')
      expect(stateOf(answer({ early }))).toBe('unknown')
    })
  })

  describe('when a first part moves almost nothing', () => {
    test('says that no saving is clear so far', () => {
      const small = answer({ early, change: 0.1, pays: 'no', proven: true })

      expect(headlineOf(small).en).toBe('No clear saving so far')
    })
  })

  describe('when the question of the test is no price', () => {
    test('says that no difference is clear so far', () => {
      expect(headlineOf(answer({ early, main: 'read' })).en).toBe('No clear difference so far')
    })
  })

  describe('when a first part proves its main number', () => {
    test('keeps its verdict', () => {
      expect(headlineOf(answer({ early, pays: 'catch', change: -25, proven: true })).en).toBe('With a catch')
    })
  })

  describe('when the whole recording proves nothing', () => {
    test('says not proven', () => {
      expect(headlineOf(answer({})).en).toBe('Not proven')
    })
  })
})

describe('stateOf', () => {
  describe('when a whole recording moves almost nothing', () => {
    test('is the same as before, not a catch', () => {
      expect(stateOf(answer({ change: -0.6, pays: 'yes', proven: true }))).toBe('same')
      expect(stateOf(answer({ change: 0.2 }))).toBe('same')
    })
  })

  describe('when almost nothing moves and something is lost', () => {
    test('stays a catch', () => {
      expect(stateOf(answer({ change: -0.6, lost: true, pays: 'catch' }))).toBe('mid')
    })
  })

  describe('when almost nothing moves and a simpler way does better', () => {
    test('stays a catch', () => {
      const simpler = { name: { en: 'one sentence', 'pt-br': 'uma frase' }, more: true }
      expect(stateOf(answer({ change: -0.6, pays: 'catch', simpler }))).toBe('mid')
    })
  })
})

describe('sentenceOf', () => {
  const saving = answer({ change: -42, pays: 'yes', proven: true })

  describe('when quality held on the recorded jobs only', () => {
    test('says it of these jobs', () => {
      const { after } = sentenceOf('en', { ...saving, onTheseJobs: true }, 'facts')
      expect(after).toBe(' cheaper, and these jobs still pass.')
    })
  })

  describe('when most items moved one way and the average may not have', () => {
    test('says both and does not call it chance', () => {
      const mostOnly = { way: 'better', unchanged: 2 } as const
      const { after } = sentenceOf('en', answer({ change: -16, mostOnly }), 'facts')
      expect(after).toBe(
        ' cheaper. Better in most of the examples that changed (2 did not), but the average may not have moved.',
      )
    })
  })
})
