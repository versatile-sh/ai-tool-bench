import { describe, expect, test } from 'bun:test'
import { toneOf } from '../../../src/data/tone.ts'
import { entries } from '../results/list.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { countsOf, homeData } from './data.server.ts'

describe('the home', () => {
  const { tools, waiting, counts, claude } = homeData()

  test('marks each tool with the verdict of the rest of the site', () => {
    for (const { tool, tone, answer } of tools) {
      const entry = entries().find((one) => one.tool === tool)!
      const site = briefScoreOf(entry.test, tool)!.answer!
      expect([tone, answer]).toEqual([toneOf(site).tone, site])
    }
  })

  test('draws the two measures of the test that answers, with both sides', () => {
    for (const { card, measures } of tools)
      expect(card.rows.map(({ id }) => id).toSorted()).toEqual(measures.toSorted())
  })

  test('counts as missing Claude every tool of the list without a test that Claude did', () => {
    const listed = [...tools.map(({ tool }) => tool), ...waiting]
    expect(claude.missing).toBe(listed.filter((tool) => !claude.tools.includes(tool)).length)
  })

  test('counts every tool once, a tool without a result under none', () => {
    expect(counts).toEqual(countsOf(tools, waiting.length))
    expect(Object.values(counts).reduce((sum, count) => sum + count, 0)).toBe(tools.length + waiting.length)
  })
})
