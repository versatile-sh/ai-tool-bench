import { describe, expect, test } from 'bun:test'
import { digestOf } from './data.server.ts'

const answers = digestOf('ai', 'flavors')?.answers ?? []
const [front] = answers
const first = answers.find(({ id }) => id === 'work-flavors-json')

describe('the page of flavors', () => {
  test('stands on the test that asked again with new files', () => {
    expect(front?.id).toBe('work-flavors-confirm')
    expect(front?.answer?.luck).toBeUndefined()
  })

  test('says that the luck of the first test was asked about again, and with how many files', () => {
    expect(first?.answer?.luck?.answered).toEqual({ examples: 60 })
  })

  test('counts the answers with something false beside the right value on both sides', () => {
    expect(front?.weak).toEqual({ without: { wrong: 1, all: 299 }, own: { wrong: 6, all: 299 } })
  })

  test('says how much cheaper it is than each simpler way', () => {
    expect(front?.over?.map(({ name, change }) => [name.en, Math.round(change * 10) / 10])).toEqual([
      ['TOON', -2.4],
      ['JSON without spaces', -2.9],
    ])
  })
})
