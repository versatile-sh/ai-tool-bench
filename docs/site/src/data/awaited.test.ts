import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { awaitedOf } from './awaited.server.ts'
import type { Case } from './model.ts'
import { parseCase } from './parse.ts'

const waiting = { model: 'claude' }
const suite = { ...suites[0]!, awaited: { one: waiting } }

const result = (model: string, tool: string, ...sides: string[]): Case =>
  parseCase(
    { id: tool, harness: { model }, arms: sides.map((name) => ({ name, role: 'candidate' })) },
    () => tool,
  )!

describe('awaitedOf', () => {
  describe('with no result of whole jobs', () => {
    test('says what the tool waits for', () => {
      expect(awaitedOf(suite, 'one', [])).toEqual(waiting)
    })

    test('does not count a result of single steps', () => {
      expect(awaitedOf(suite, 'one', [result('none', 'one', 'one')])).toEqual(waiting)
    })

    test('does not count the whole jobs of another tool', () => {
      expect(awaitedOf(suite, 'one', [result('claude', 'other', 'other')])).toEqual(waiting)
    })
  })

  describe('with a result of whole jobs', () => {
    test('waits for nothing when the case is about the tool', () => {
      expect(awaitedOf(suite, 'one', [result('claude', 'one')])).toBeUndefined()
    })

    test('waits for nothing when the tool is one of the sides', () => {
      expect(awaitedOf(suite, 'one', [result('claude', 'sessions', 'two', 'one')])).toBeUndefined()
    })
  })

  describe('with a tool that no test is planned for', () => {
    test('says nothing', () => {
      expect(awaitedOf(suite, 'other', [])).toBeUndefined()
    })
  })
})
