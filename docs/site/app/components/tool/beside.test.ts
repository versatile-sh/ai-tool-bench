import { describe, expect, test } from 'bun:test'
import type { Answer } from '../../../src/data/scorecard.ts'
import { reasonOf } from './beside.tsx'

const answer = (more: Partial<Answer>): Answer => ({
  main: 'price',
  change: -20,
  proven: true,
  failed: false,
  lost: false,
  ...more,
})

const said = (more: Partial<Answer>): string => reasonOf(answer(more))[0]

describe('reasonOf', () => {
  test('says that something is lost where a cheaper side got fewer right or lost part of the text', () => {
    expect([said({ fewer: true }), said({ spoiled: true, lost: true })]).toEqual([
      'Loses something',
      'Loses something',
    ])
  })

  test('calls a catch a proven saving that loses something small', () => {
    expect(said({ lost: true })).toBe('With a catch')
  })

  test('says what else a colour means', () => {
    expect([said({ change: 20 }), said({}), said({ doubt: true }), said({ proven: false })]).toEqual([
      'Uses more',
      'Saves',
      'With a catch',
      'No clear difference',
    ])
  })
})
