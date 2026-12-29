import { describe, expect, test } from 'bun:test'
import type { Answer } from './scorecard.ts'
import { toneOf } from './tone.ts'

const saving: Answer = { main: 'price', change: -10, proven: true, failed: false, lost: false }

describe('a saving that all questions together could make luck', () => {
  test('is green only with a catch', () => {
    expect(toneOf({ ...saving, luck: { p: 0.09, questions: 44 } })).toEqual({ tone: 'good', catch: true })
  })

  test('has no catch when the correction rules luck out', () => {
    expect(toneOf(saving)).toEqual({ tone: 'good', catch: false })
  })
})
