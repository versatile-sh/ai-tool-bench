import { describe, expect, test } from 'bun:test'
import { entriesOf } from './entries.ts'

describe('entriesOf', () => {
  test('counts the tests of single commands as one', () => {
    expect(entriesOf([{}, { command: 'grep' }, { command: 'ls' }, {}])).toBe(3)
  })

  test('counts every test where none is of one command', () => {
    expect(entriesOf([{}, {}])).toBe(2)
  })
})
