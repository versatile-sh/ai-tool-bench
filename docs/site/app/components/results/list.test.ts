import { describe, expect, test } from 'bun:test'
import { en } from '../../../src/i18n/en.ts'
import type { Entry } from './list.server.ts'
import { suites } from '../../../src/suites.ts'
import { entries, waiting } from './list.server.ts'
import { useOf, verdictOf, type Speech } from './words.ts'

const speech: Speech = { language: 'en', tag: 'en', t: (english) => english, copy: en }

const graph: Entry = {
  tool: 'graph',
  kind: 'search',
  purpose: { en: 'Keeps a map', 'pt-br': 'Guarda um mapa' },
  what: { en: 'Keeps a map of the code.', 'pt-br': 'Guarda um mapa do código.' },
  test: 'short',
  href: '/ai/graph',
  tests: 2,
  main: {
    name: { en: 'Short jobs', 'pt-br': 'Tarefas curtas' },
    href: '/ai/graph/tests/short',
    items: 32,
  },
  text: false,
  measures: ['done', 'cost', 'time', 'written'],
  unused: false,
  idle: [],
  state: 'saves-quality-held',
  readings: {},
}

describe('the order of the tools', () => {
  test('goes by the size of the main test and then the name, never by a result', () => {
    const list = entries()
    const expected = list.toSorted((a, b) => b.main.items - a.main.items || a.tool.localeCompare(b.tool))
    expect(list.length).toBeGreaterThan(0)
    expect(list.map(({ tool }) => tool)).toEqual(expected.map(({ tool }) => tool))
  })
})

describe('a tool that waits for our test', () => {
  const tools = suites.flatMap(({ awaited }) => Object.keys(awaited))

  test('stands in the list once, with or without first results', () => {
    const listed = [...entries(), ...waiting()].map(({ tool }) => tool)
    expect(tools.filter((tool) => listed.filter((other) => other === tool).length !== 1)).toEqual([])
  })
})

describe('the verdict of a tool', () => {
  describe('when a simpler option costs less', () => {
    test('says first what the tool does against the agent alone', () => {
      const control = { en: 'One plain sentence', 'pt-br': 'Uma frase simples' }
      const entry: Entry = { ...graph, state: 'costs-more', alone: 'saves-quality-held', control }
      expect(verdictOf(entry, speech)).toBe(
        'Cheaper, and the work held up. One plain sentence costs even less in most examples.',
      )
    })
  })

  describe('when the agent never used the tool', () => {
    test('claims nothing and says how many runs went without it', () => {
      const entry: Entry = { ...graph, unused: true, runs: { used: 0, of: 32 } }
      expect(verdictOf(entry, speech)).toBe('This test says nothing about the tool.')
      expect(useOf(entry, speech)).toBe('Installed, but never used in 32 runs.')
    })
  })

  describe('when only another test went without the tool', () => {
    test('names that test', () => {
      const entry: Entry = {
        ...graph,
        runs: { used: 48, of: 110 },
        idle: [{ en: 'Long jobs', 'pt-br': 'Tarefas longas' }],
      }
      expect(useOf(entry, speech)).toBe('Used in 48 of 110 runs. Never used in “Long jobs”.')
    })
  })
})
