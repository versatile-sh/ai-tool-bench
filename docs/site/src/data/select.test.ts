import { describe, expect, test } from 'bun:test'
import {
  CALLS,
  callsIn,
  INSTALLED,
  keyOf,
  STATES,
  TABLE,
  TABLE_AT,
  type Table,
} from './select-calls.server.ts'
import { CATEGORIES, NAMES, WHYS } from './select-names.ts'
import { SOURCE } from './select.ts'
import type { Words } from './status.ts'

const entries = TABLE.today.states.flatMap((group) => group.entries)
const both = ({ en, 'pt-br': pt }: Words): boolean => en.trim() !== '' && pt.trim() !== ''

describe('the copy of the table that our own program writes', () => {
  test('leads to its own commit, or to the released table while it is in no commit yet', () => {
    expect(TABLE.commit ?? TABLE.released).toMatch(/^([0-9a-f]{40}|v\d+\.\d+\.\d+)$/)
    const at = TABLE.commit ?? TABLE.released
    expect(TABLE_AT).toBe(SOURCE.repository && `${SOURCE.repository}/blob/${at}/tables/today.json`)
    expect(INSTALLED).toBe(TABLE.commit ? undefined : TABLE.released.slice(1))
  })

  test('names the version that brings the calls that people do not have yet', () => {
    expect(TABLE.upcoming).toMatch(/^v\d+\.\d+\.\d+$/)
    expect(Bun.semver.order(TABLE.upcoming.slice(1), TABLE.released.slice(1))).toBe(
      TABLE.next.length > 0 ? 1 : 0,
    )
  })

  test('marks for the next version only calls that it has', () => {
    const ids = new Set(entries.map(({ id }) => id))
    expect(TABLE.next.filter((id) => !ids.has(id))).toEqual([])
    expect(
      CALLS.filter(({ next }) => next)
        .map(({ id }) => id)
        .toSorted(),
    ).toEqual(TABLE.next.toSorted())
  })

  test('has states that this site knows, and every call once', () => {
    expect(TABLE.today.states.map(({ state }) => state).filter((state) => !STATES[state])).toEqual([])
    expect(new Set(entries.map(({ id }) => id)).size).toBe(entries.length)
    expect(entries.length).toBeGreaterThan(0)
  })

  test('has the facts of every call, and of no other', () => {
    expect(Object.keys(TABLE.facts).toSorted()).toEqual(entries.map(({ id }) => id).toSorted())
  })
})

/** When one of these fails after a new copy, the list that it prints is what src/data/select-names.ts still needs. */
describe('our own words for that table', () => {
  test('name every call in both languages', () => {
    const missing = entries
      .map(({ id }) => keyOf(id))
      .filter((key) => !both(NAMES[key] ?? { en: '', 'pt-br': '' }))
    expect(missing).toEqual([])
  })

  test('give each call the English name that the program gives it, without a version', () => {
    const named = entries.map(({ id, name }) => [
      keyOf(id),
      name.replace(id, keyOf(id)).replace(/^(\S+) \d\S*/, '$1'),
    ])
    expect(named.filter(([key = '', name]) => NAMES[key]?.en !== name)).toEqual([])
  })

  test('keep no name whose call is gone', () => {
    const keys = new Set(entries.map(({ id }) => keyOf(id)))
    expect(Object.keys(NAMES).filter((key) => !keys.has(key))).toEqual([])
  })

  test('say every reason in both languages', () => {
    const missing = entries.flatMap(({ why }) =>
      both(WHYS[why]?.said ?? { en: '', 'pt-br': '' }) ? [] : [why],
    )
    expect([...new Set(missing)]).toEqual([])
  })
})

describe('what a person is doing where a call helps', () => {
  test('has a name in both languages for everything that the table names', () => {
    const missing = entries.flatMap(({ category }) =>
      category === undefined || both(CATEGORIES[category] ?? { en: '', 'pt-br': '' }) ? [] : [category],
    )
    expect([...new Set(missing)]).toEqual([])
  })

  test('stands in every entry or in none', () => {
    const said = entries.filter(({ category }) => category !== undefined)
    expect([0, entries.length]).toContain(said.length)
  })
})

describe('the calls that our own program knows', () => {
  const table: Table = {
    commit: '',
    upcoming: 'v9.0.0',
    released: 'v0.1.0',
    start: [],
    next: ['new.one'],
    today: {
      from: 'results',
      states: [
        {
          state: 'On',
          entries: [{ id: 'jq 1.2', name: 'jq 1.2 for x', why: 'proven', measured: '7% less' }],
        },
        {
          state: 'Left alone',
          entries: [{ id: 'new.one', name: 'a new one', category: 'Data', why: 'a new reason' }],
        },
      ],
    },
    facts: { 'jq 1.2': { tool: 'jq', typed: 'cat' } },
  }

  test('are as many as the table has, in its order and in its states', () => {
    expect(CALLS.map(({ id }) => id)).toEqual(entries.map(({ id }) => id))
    for (const { state, entries: own } of TABLE.today.states)
      expect(own.map(({ id }) => CALLS.find((call) => call.id === id)?.standing)).toEqual(
        own.map(() => STATES[state]),
      )
  })

  test('take their state, their reason and their facts from it, and keep its words where we have none', () => {
    expect(callsIn(table)).toMatchObject([
      { id: 'jq 1.2', standing: 'on', reason: 'proven', counted: true, tool: 'jq', typed: 'cat' },
      {
        id: 'new.one',
        standing: 'off',
        next: true,
        reason: 'a new reason',
        counted: false,
        name: { en: 'a new one', 'pt-br': 'a new one' },
        category: { en: 'Data', 'pt-br': 'Dados' },
        said: { en: 'a new reason', 'pt-br': 'a new reason' },
      },
    ])
  })

  test('stand in for one command alone, without a pipe, a second command or a place on a disk', () => {
    for (const { typed = '', plain = '', ending = '' } of CALLS) {
      expect(typed).not.toMatch(/[|;&$*/~]/)
      expect(plain).not.toMatch(/[|;&$*/~]/)
      expect(ending).toMatch(/^(\.\w+)?$/)
    }
  })

  test('go to a tool of somebody else or are our own, never both', () => {
    expect(CALLS.filter(({ tool, plain, ours }) => tool && (plain || ours)).map(({ id }) => id)).toEqual([])
  })

  test('name the side of a test whenever they name the test', () => {
    expect(CALLS.filter((call) => Boolean(call.test) !== Boolean(call.side)).map(({ id }) => id)).toEqual([])
  })
})

describe('where one gets our own tool', () => {
  test('is a repository on GitHub, or nowhere, and only a public one has a release', () => {
    expect(SOURCE.repository).toMatch(/^(https:\/\/github\.com\/[\w-]+\/[\w-]+)?$/)
    expect(SOURCE.released && !SOURCE.repository).toBe(false)
  })
})
