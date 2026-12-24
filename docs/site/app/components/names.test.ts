import { describe, expect, test } from 'bun:test'
import { allSuites } from '../../src/suites.ts'
import { displayTool } from './bench.tsx'

const tools = allSuites.flatMap((suite) => Object.entries(suite.tools))

describe('the name of a tool', () => {
  test.each(tools)('has one spelling on its page and in every table: %s', (id, tool) => {
    expect(displayTool(id)).toBe(tool.name ?? id)
  })
})
