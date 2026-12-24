import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { portugueseOfSaid } from './said.ts'
import { suiteData } from './store.server.ts'

describe('the plain words of a proven verdict', () => {
  test('turn a shorter or longer thing into Portuguese', () => {
    expect(portugueseOfSaid('shorter output')).toBe('saída menor')
    expect(portugueseOfSaid('longer page after the cut of the host')).toBe(
      'página maior depois do corte do programa do agente',
    )
  })

  test('exist in Portuguese for every verdict in the results', () => {
    const said = suites
      .flatMap((suite) => suiteData(suite).cases)
      .flatMap((entry) => entry.comparisons.flatMap((c) => Object.values(c.metrics)))
      .flatMap((metric) => metric.says ?? [])

    expect(said.filter((phrase) => !portugueseOfSaid(phrase))).toEqual([])
  })

  test('are built from the name of the measure for a count the engine names by itself', () => {
    expect(portugueseOfSaid('fewer tool calls')).toBe('menos chamadas de ferramenta')
  })
})
