import { describe, expect, test } from 'bun:test'
import { allSuites, skillSuite, suiteOfCase, suites } from '../suites.ts'
import { answers } from './answers.server.ts'
import { evalList } from './evals.server.ts'
import { suiteData } from './store.server.ts'

describe('the test of a skill', () => {
  test('belongs to the skills, and any other test to the tools', () => {
    expect(suiteOfCase('skill-unslop')).toBe(skillSuite)
    expect(suiteOfCase('rtk-commands')).toBe(suites[0])
  })

  test('stands in no list of the tools', () => {
    const listed = [...answers(), ...evalList()].filter(({ tool }) => tool in skillSuite.tools)

    expect(suites).not.toContain(skillSuite)
    expect(listed).toEqual([])
  })

  test('is read once, by the suite that it belongs to', () => {
    const ids = allSuites.flatMap((suite) => suiteData(suite).cases.map(({ id, tool }) => `${id} ${tool}`))

    expect(new Set(ids).size).toBe(ids.length)
    expect(suiteData(skillSuite).cases.every(({ id }) => id.startsWith('skill-'))).toBe(true)
  })
})
