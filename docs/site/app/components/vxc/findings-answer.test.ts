import { describe, expect, test } from 'bun:test'
import { toolHead } from '../tool/data.server.ts'
import { findingsAnswer } from './findings-answer.ts'

describe('the test of the findings', () => {
  test('says the same word in the list of the tool as everywhere else', () => {
    const row = toolHead('ai', 'vxc')?.tests.find((entry) => entry.id === 'vxc-findings')

    expect(row?.word).toEqual(findingsAnswer('vxc-findings')?.word)
    expect(row?.answer).toBeUndefined()
  })

  test('is the only test that answers without a number', () => {
    expect(findingsAnswer('vxc-lint-cold')).toBeUndefined()
  })
})
