import { describe, expect, test } from 'bun:test'
import { suites } from '../../../src/suites.ts'
import { toolHead } from './data.server.ts'
import { shortName } from './short-names.ts'

const rows = suites.flatMap((suite) =>
  Object.keys(suite.tools).flatMap((tool) => toolHead(suite.id, tool)?.tests ?? []),
)

describe('the name of a test in the list', () => {
  test('has four words at most in both languages; a command stands for itself', () => {
    const long = rows
      .filter((row) => !row.command)
      .flatMap((row) => Object.values(shortName(row)))
      .filter((name) => name.split(' ').length > 4)

    expect(rows.length).toBeGreaterThan(0)
    expect(long).toEqual([])
  })
})
