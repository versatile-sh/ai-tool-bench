import { describe, expect, test } from 'bun:test'
import { COST, type Choice } from '../../../src/data/choices.ts'
import type { Tone } from '../../../src/data/tone.ts'
import { badgesOf } from './badges.ts'
import type { Row } from './data.server.ts'

type Given = Pick<Row, 'change' | 'facts'> & { tone: Tone; caught?: boolean } & Partial<
    Pick<Choice, 'metric' | 'named'>
  >

const said = ({ change, facts, tone, caught = false, metric = 'tokens', named }: Given): string[] =>
  badgesOf('en', {
    choice: { metric, named },
    change,
    facts,
    toned: { tone, catch: caught },
    word: { en: 'Too few examples', 'pt-br': 'Poucos exemplos' },
  }).map((badge) => `${badge.tone}: ${badge.text}`)

describe('the badge of a job', () => {
  test('says a gain with its number, and a catch in a yellow one beside it', () => {
    expect(said({ change: -40, tone: 'good' })).toEqual(['good: 40% less to read'])
    expect(said({ change: -40, tone: 'good', metric: COST, caught: true })).toEqual([
      'good: 40% cheaper',
      'even: with a catch',
    ])
  })

  test('says the price of whole jobs where a named loss was weighed against it, all of it in yellow', () => {
    const named = { test: 'whole', change: -20, examples: 1, parts: [] }
    expect(said({ change: -70, tone: 'even', named })).toEqual(['even: 20% cheaper', 'even: with a catch'])
  })

  test('says what is lost and not what is saved, where the work gets worse', () => {
    expect(said({ change: -50, tone: 'bad', facts: { kept: 2, of: 3 } })).toEqual(['bad: loses 1 in 3'])
    expect(said({ change: -50, tone: 'bad' })).toEqual(['bad: the work gets worse'])
    expect(said({ change: 30, tone: 'bad', facts: { kept: 2, of: 3 } })).toEqual(['bad: 30% more to read'])
  })

  test('has no number while nothing is clear', () => {
    expect(said({ change: -8, tone: 'even' })).toEqual(['even: no clear difference'])
    expect(said({ change: -0.4, tone: 'even' })).toEqual(['even: no difference'])
    expect(said({ change: undefined, tone: 'none' })).toEqual(['none: Too few examples'])
  })
})
