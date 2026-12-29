import { describe, expect, test } from 'bun:test'
import { labelOf } from './labels.ts'
import { parseCase } from './parse.ts'
import { releaseOf, releaseWords } from './release.ts'
import { suites } from '../suites.ts'

const address = (tag: string) => `https://github.com/someone/thing/releases/download/${tag}/thing`

const entryWith = (publicWith?: string) =>
  parseCase(
    {
      id: 'fixture',
      ...(publicWith && { public_with: publicWith }),
      items: [{ id: 'one' }],
      arms: [{ name: 'thing', role: 'candidate', tool: { name: 'thing', version: '1.0.0' } }],
      harness: { judge: 'a program' },
      inputs: {
        thing: { kind: 'file', url: address('v2.0.0'), sha256: 'ab' },
        other: { kind: 'file', url: address('v1.0.0'), sha256: 'cd' },
      },
    },
    () => 'thing',
  )!

describe('a case whose program becomes public with a later release', () => {
  const entry = entryWith('2.0.0')

  test('has no address for that program and keeps its checksum', () => {
    expect(entry.inputs).toEqual([
      { name: 'thing', kind: 'file', pin: 'ab', unreleased: true },
      { name: 'other', kind: 'file', pin: 'cd', url: address('v1.0.0') },
    ])
  })

  test('says so in place of the version, in both languages', () => {
    expect(releaseWords('Thing', releaseOf(entry))).toEqual({
      en: 'Thing, not released yet',
      'pt-br': 'Thing, ainda não lançado',
    })
  })

  test('takes no version from the address for the name of the side', () => {
    expect(labelOf(suites[0]!, entry, 'thing').en).toBe('thing')
  })
})

describe('a case whose program is out', () => {
  const entry = entryWith()

  test('keeps every address and shows the version', () => {
    expect(entry.inputs.map(({ url }) => url)).toEqual([address('v2.0.0'), address('v1.0.0')])
    expect(releaseWords('Thing', releaseOf(entry))?.en).toBe('Thing 1.0.0')
    expect(labelOf(suites[0]!, entry, 'thing').en).toBe('thing\u00a02.0.0')
  })
})
