import { describe, expect, test } from 'bun:test'
import { CALLS, REPOSITORY } from './select.ts'

describe('the calls that our own tool knows', () => {
  test('are named once each', () => {
    expect(new Set(CALLS.map(({ call }) => call)).size).toBe(CALLS.length)
  })

  test('go to a tool or to a shorter way of typing, never to both and never to nothing', () => {
    for (const { call, tool, plain } of CALLS)
      expect([call, Boolean(tool) !== Boolean(plain)]).toEqual([call, true])
  })

  test('stand in for one command alone, without a pipe, a second command or a place on a disk', () => {
    for (const { typed = '', plain = '', ending = '' } of CALLS) {
      expect(typed).not.toMatch(/[|;&$*/~]/)
      expect(plain).not.toMatch(/[|;&$*/~]/)
      expect(ending).toMatch(/^(\.\w+)?$/)
    }
  })

  test('name the side of a test whenever they name the test', () => {
    for (const { call, test: id, side } of CALLS) expect([call, Boolean(id)]).toEqual([call, Boolean(side)])
  })
})

describe('the address of our own tool', () => {
  test('is empty or a page that everybody can open', () => {
    expect(REPOSITORY).toMatch(/^(https:\/\/\S+)?$/)
  })
})
