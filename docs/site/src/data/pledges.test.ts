import { describe, expect, test } from 'bun:test'
import type { Arm, Item, Pledge } from './model.ts'
import { pledgesOf } from './pledges.ts'

const arms = [
  { name: 'original', role: 'baseline' },
  { name: 'tool', role: 'candidate' },
] as Arm[]

const item = (id: string, characters: number): Item => ({
  id,
  slug: id,
  paired: false,
  exitCodes: {},
  commands: {},
  metrics: {},
  outcomes: {},
  texts: { original: [{ characters }], tool: [{ characters: 1 }] },
})

const pledge = (name: string, check: string, broken: string[]): Pledge => ({
  name,
  check,
  broken,
  arm: 'tool',
  quote: 'It says so.',
  source: 'https://example.org',
  total: 5,
  passed: 5 - broken.length,
})

const items = [item('long', 900), item('short', 90), item('other', 9)]

describe('the promises of a tool', () => {
  test('are not there for a test that checks none', () => {
    expect(pledgesOf({ pledges: [], items, arms })).toBeUndefined()
  })

  test('counts the broken ones and puts the one shown by example first and the kept ones last', () => {
    const pledges = [
      pledge('kept', 'exit-code', []),
      pledge('longer', 'not-longer', ['other']),
      pledge('silent', 'announced', ['long', 'short']),
    ]

    const found = pledgesOf({ pledges, items, arms })

    expect(found?.broken).toBe(2)
    expect(found?.rows.map((one) => one.name)).toEqual(['silent', 'longer', 'kept'])
    expect(found?.example?.id).toBe('short')
  })

  test('shows the first broken promise by example when every cut was announced', () => {
    const pledges = [pledge('kept', 'exit-code', []), pledge('longer', 'not-longer', ['long', 'other'])]

    expect(pledgesOf({ pledges, items, arms })?.example?.id).toBe('other')
  })

  test('shows no example when none was broken', () => {
    const found = pledgesOf({ pledges: [pledge('kept', 'exit-code', [])], items, arms })

    expect(found).toMatchObject({ broken: 0 })
    expect(found?.example).toBeUndefined()
  })
})
