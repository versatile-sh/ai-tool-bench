import { describe, expect, test } from 'bun:test'
import { declaredOf } from './declared.ts'
import { parseCase } from './parse.ts'
import { releaseOf } from './release.ts'
import { versionOf } from './version.ts'

const side = (name: string, version?: string) => ({
  name,
  role: 'candidate',
  ...(version && { tool: { name, version } }),
})

const entryWith = (arms: unknown[], limits = 'Version tested: rtk 1.0.0.', stated?: unknown[]) => {
  const entry = parseCase(
    { id: 'fixture', limits, items: [{ id: 'one' }], arms, harness: { judge: 'a program' } },
    () => 'rtk',
  )!
  return stated ? { ...entry, declared: declaredOf({ arms: stated }) } : entry
}

describe('versionOf', () => {
  describe('when the side with the tool states its version', () => {
    test('takes it from the result before the sentence of the limits', () => {
      const entry = entryWith([side('rtk', '1.4.0')])

      expect(versionOf(entry)).toBe('1.4.0')
      expect(releaseOf(entry).tested).toBe('1.4.0')
    })

    test('takes it from the case file when the result has none', () => {
      const entry = entryWith([side('rtk')], 'No version here.', [side('rtk', '1.4.0')])

      expect(versionOf(entry)).toBe('1.4.0')
    })
  })

  describe('when two sides with another name state different versions', () => {
    test('takes neither', () => {
      const entry = entryWith([side('one', '2.0.0'), side('two', '3.0.0')], 'No version here.')

      expect(versionOf(entry)).toBeUndefined()
    })
  })

  describe('when no side states a version', () => {
    test('reads the sentence of the limits', () => {
      expect(releaseOf(entryWith([side('rtk')])).tested).toBe('1.0.0')
    })
  })
})
