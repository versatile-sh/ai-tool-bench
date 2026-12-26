import { describe, expect, test } from 'bun:test'
import { caseOf } from '../../../src/data/store.server.ts'
import { suites } from '../../../src/suites.ts'
import { digestOf } from './data.server.ts'
import { byQuestion, rightWays } from './right.ts'

const said = suites[0] && caseOf(suites[0], 'memory-said', 'ai-memory')

describe.skipIf(!said)('a tool that is there to remember', () => {
  test('shows every side with both counts, the hidden check first', () => {
    const ways = rightWays(said?.standings ?? [])

    expect(ways.map(({ arm, checked, right }) => [arm, checked?.passed, right.passed])).toEqual([
      ['nothing', 0, 0],
      ['own-memory', 15, 7],
      ['ai-memory', 20, 16],
      ['old-session', 16, 8],
    ])
  })

  test('begins with the main question and names all four sides in every test', () => {
    const tests = digestOf('ai', 'ai-memory')?.plain?.tests ?? []

    expect(tests.map(({ id }) => id)).toEqual([
      'memory-said',
      'memory-found',
      'memory-changed',
      'memory-not-needed',
    ])
    expect(tests.map(({ ways }) => ways.length)).toEqual([4, 4, 4, 4])
  })
})

test('the test that only asks for the price stands last', () => {
  expect(byQuestion([{ id: 'memory-not-needed' }, { id: 'memory-said' }]).map(({ id }) => id)).toEqual([
    'memory-said',
    'memory-not-needed',
  ])
})
