import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { speaker } from './answers.server.ts'
import { ledger } from './ledger.server.ts'
import type { Group } from './ledger.ts'
import { suiteData } from './store.server.ts'

const tests = suites.flatMap((suite) => {
  const cases = new Map(suiteData(suite).cases.map((entry) => [entry.id, entry]))
  return ledger(new URLSearchParams(), suite.id).groups.map((group) => ({
    suite,
    group,
    entry: cases.get(group.id)!,
    sides: group.sides.filter((side) => side.role === 'candidate'),
  }))
})

const source = { kind: 'bench' } as const

const groupWith = (...arms: string[]): Group => ({
  section: 'pieces',
  source,
  suite: 'ai',
  tool: 'tool',
  id: 'fixture',
  name: 'fixture',
  unit: { en: 'file', 'pt-br': 'arquivo' },
  deciding: 'cost',
  sides: arms.map((arm) => ({
    key: arm,
    arm,
    label: { en: arm, 'pt-br': arm },
    role: 'candidate',
    lines: [],
    source,
    proof: '',
  })),
})

describe('speaker', () => {
  test('is never a side that a measure left out of judging', () => {
    const wrong = tests.flatMap(({ suite, group, entry }) => {
      const arm = speaker(suite, group)?.arm
      return entry.metrics.some((metric) => arm && metric.except?.[arm]) ? [`${group.id}: ${arm}`] : []
    })

    expect(wrong).toEqual([])
  })

  describe('in a test of pieces with several sides of a tool', () => {
    test('is declared or carries the name of the tool, and is not guessed from the order', () => {
      const guessed = tests
        .filter(({ group, sides }) => group.section === 'pieces' && sides.length > 1)
        .filter(
          ({ suite, group, sides }) =>
            !suite.headline[group.id] && !sides.some((side) => side.arm === group.tool),
        )
        .map(({ group }) => group.id)

      expect(guessed).toEqual([])
    })
  })

  describe('in a test with several sides of a tool', () => {
    const declared = { ...suites[0]!, headline: { fixture: ['tool-with-a-rule'] } }
    test('is the one that the suite declares for the test', () => {
      const group = groupWith('tool', 'tool-with-a-rule', 'other')

      expect(speaker(declared, group)?.arm).toBe('tool-with-a-rule')
    })

    test('is else the one named after the tool', () => {
      expect(speaker(declared, groupWith('tool', 'other'))?.arm).toBe('tool')
    })

    test('is else the newest one', () => {
      expect(speaker(declared, groupWith('older', 'newer'))?.arm).toBe('newer')
    })
  })
})
