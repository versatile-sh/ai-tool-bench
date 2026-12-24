import { describe, expect, test } from 'bun:test'
import { parseCase } from './parse.ts'

const kept = { characters: 812, sha256: 'ab', withheld: 'holds the e-mail address of a person' }

const found = parseCase(
  { id: 'a-case', items: [{ id: 'one', texts: { raw: [kept], tool: [{ file: 'one.raw.txt' }] } }] },
  () => 'tool',
)

describe('parseCase', () => {
  describe('when a measured text is withheld', () => {
    test('keeps its size and why it is not published, without a file', () => {
      expect(found?.items[0]?.texts['raw']).toEqual([{ file: undefined, ...kept }])
    })
  })

  describe('when a text is published', () => {
    test('keeps its file', () => {
      expect(found?.items[0]?.texts['tool']?.[0]?.file).toBe('one.raw.txt')
    })
  })
})
