import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import { evalList } from './evals.server.ts'
import { recordedOf, sessionsOf } from './recorded.ts'

type Ran = { items: { runs?: { values: Record<string, Record<string, (number | null)[]>> } }[] }

const priced = (id: string): number => {
  const file: Ran = JSON.parse(readFileSync(join(dataRoot(), 'results', `${id}.json`), 'utf8'))
  return file.items
    .flatMap(({ runs }) => Object.values(runs?.values['cost in dollars'] ?? {}))
    .flat()
    .filter((value) => value !== null).length
}

const claude = [...new Set(evalList().flatMap(({ id, model }) => (model && model !== 'none' ? [id] : [])))]

const pass = (total: number) => ({ passed: total, total })

describe('the tests that Claude did', () => {
  test('count every session that the results files hold, each test once', () => {
    expect(recordedOf([]).sessions).toBe(claude.reduce((sum, id) => sum + priced(id), 0))
    expect(recordedOf([]).tests).toBe(claude.length)
  })

  test('leave only the other tools missing', () => {
    const { tools, missing } = recordedOf(['a tool without any test'])
    expect(tools).not.toContain('a tool without any test')
    expect(missing).toBe(1)
    expect(recordedOf(tools).missing).toBe(0)
  })

  describe('a job judged by several checks', () => {
    test('counts each side once, by the check that judged the most', () => {
      const item = { outcomes: { right: { plain: pass(5), tool: pass(4) }, named: { plain: pass(3) } } }
      expect(sessionsOf([item])).toBe(9)
    })
  })
})
