import { describe, expect, test } from 'bun:test'
import type { Answer } from '../../../src/data/scorecard.ts'
import { toneOf } from '../../../src/data/tone.ts'
import { answerWords, headlineOf, sentenceOf } from './words.ts'

const early = { pairs: 41, of: 144 }

const answer = (part: Partial<Answer>): Answer => ({
  main: 'price',
  change: 2,
  proven: false,
  failed: false,
  lost: false,
  ...part,
})

describe('headlineOf', () => {
  describe('when a first part proves nothing', () => {
    test('says that no saving is clear so far, in yellow', () => {
      expect(headlineOf(answer({ early })).en).toBe('No clear saving so far')
      expect(toneOf(answer({ early })).tone).toBe('even')
    })
  })

  describe('when a first part moves almost nothing', () => {
    test('says that no saving is clear so far', () => {
      const small = answer({ early, change: 0.1, proven: true })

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
      expect(headlineOf(answer({ early, change: -25, proven: true })).en).toBe('Yes')
    })
  })

  describe('when the whole recording proves nothing', () => {
    test('says that no difference is clear', () => {
      expect(headlineOf(answer({}))).toEqual({ en: 'No clear difference', 'pt-br': 'Sem diferença clara' })
    })
  })
})

describe('answerWords', () => {
  const saving = { change: -25, proven: true }

  test('says the catch behind a yes, where no badge can stand beside it', () => {
    const simpler = { name: { en: 'grep', 'pt-br': 'grep' }, more: false }

    expect(answerWords(answer(saving)).en).toBe('Yes')
    expect(answerWords(answer({ ...saving, simpler }))).toEqual({
      en: 'Yes, with a catch',
      'pt-br': 'Sim, com ressalva',
    })
  })

  test('says what the catch is where the work may have got worse', () => {
    expect(answerWords(answer({ ...saving, doubt: true }))).toEqual({
      en: 'Saves, but may make more mistakes',
      'pt-br': 'Economiza, mas pode errar mais',
    })
  })

  test('says that almost nothing changes, also where something is lost', () => {
    expect(answerWords(answer({ change: -0.6, proven: true, lost: true, doubt: true })).en).toBe(
      'Almost no change',
    )
  })

  test('is a no where a saving goes with fewer right answers', () => {
    expect(answerWords(answer({ ...saving, fewer: true, doubt: true })).en).toBe('No')
    expect(sentenceOf('en', answer({ ...saving, fewer: true, doubt: true }), 'facts').after).toBe(
      ' cheaper, but fewer jobs came out right.',
    )
  })
})

describe('sentenceOf', () => {
  const saving = answer({ change: -42, proven: true })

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
