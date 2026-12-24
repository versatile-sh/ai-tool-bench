import { describe, expect, test } from 'bun:test'
import { releaseIn, newerWords, releaseWords } from './release.ts'

describe('releaseIn', () => {
  test('reads the newest release when the test used it', () => {
    expect(releaseIn('rtk 1.4.0, the newest release on 23 December 2026.')).toEqual({
      tested: '1.4.0',
      newest: '1.4.0',
    })
  })

  test('reads both when the test used an older one', () => {
    expect(releaseIn('rtk 0.45.0. The newest release on 23 December 2026 is 1.4.0.')).toEqual({
      tested: '0.45.0',
      newest: '1.4.0',
    })
  })

  test('takes the higher of two versions that ran in one test', () => {
    const said = 'caveman 4.0.1 and 4.1.0. The newest release on 23 December 2026 is 5.1.0.'

    expect(releaseIn(said).tested).toBe('4.1.0')
  })

  test('keeps the version that ran when a later release holds the same file', () => {
    const said =
      'the file AGENTS.md of ponytail as in 5.3.2; the same file is in 5.4.0, the newest release on 23 December 2026.'

    expect(releaseIn(said)).toEqual({ tested: '5.3.2', newest: '5.4.0' })
  })

  test('gives no version to a text that has no number', () => {
    const said =
      'the text of caveman of July 2026; the source names no number. The newest release on 23 December 2026 is 5.1.0.'

    expect(releaseIn(said)).toEqual({ tested: undefined, newest: '5.1.0' })
  })
})

describe('a test of one linter against another', () => {
  const said =
    'vxc at commit f8b51309, which has the program code of release 0.5.0, against golangci-lint 2.15.0. The newest releases on 23 December 2026 are vxc 0.6.1 and golangci-lint 2.16.0, which was one week old on the day of the test.'

  test('keeps the version of each side apart', () => {
    expect(releaseIn(said)).toEqual({
      tested: '0.5.0',
      newest: '0.6.1',
      against: { name: 'golangci-lint', tested: '2.15.0', newest: '2.16.0' },
    })
  })

  test('names both versions and the newest of both', () => {
    expect(releaseWords('vxc', releaseIn(said))?.en).toBe(
      'vxc 0.5.0 against golangci-lint 2.15.0. The newest releases are vxc 0.6.1 and golangci-lint 2.16.0.',
    )
  })

  test('names only the side that has a newer one', () => {
    const against = { name: 'golangci-lint', tested: '2.16.0', newest: '2.16.0' }

    expect(newerWords('vxc', { tested: '0.6.0', newest: '0.6.1', against })?.en).toBe(
      'The newest vxc is 0.6.1.',
    )
    expect(newerWords('vxc', { tested: '0.6.1', newest: '0.6.1', against })).toBeUndefined()
  })
})

describe('releaseWords', () => {
  test('names the newest release beside an older one', () => {
    expect(releaseWords('rtk', { tested: '1.2.0', newest: '1.4.0' })?.en).toBe(
      'rtk 1.2.0. The newest release is 1.4.0.',
    )
  })

  test('says when the test used the newest one', () => {
    expect(releaseWords('rtk', { tested: '1.4.0', newest: '1.4.0' })?.['pt-br']).toBe(
      'rtk 1.4.0, a versão mais nova',
    )
  })

  test('says nothing when nothing is known', () => {
    expect(releaseWords('rtk', {})).toBeUndefined()
  })
})
