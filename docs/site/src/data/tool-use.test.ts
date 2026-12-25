import { describe, expect, test } from 'bun:test'
import { parseCase } from './parse.ts'
import { neverUsed, toolUseOf } from './tool-use.ts'

const runs = (used: number) => ({ toolRuns: { used, of: 32, where: 'the report of the source' } })

describe('toolUseOf', () => {
  describe('when the tool was never used', () => {
    const use = toolUseOf('Graphify', runs(0), true)

    test('marks the test and says it in both languages', () => {
      expect(use?.unused).toBe(true)
      expect(use?.words.en).toStartWith('Installed, never used: Graphify was not used in any of 32 runs.')
      expect(use?.words['pt-br']).toStartWith('Instalado, nunca usado')
    })
  })

  describe('when the tool was used in some runs', () => {
    test('counts them', () => {
      expect(toolUseOf('rtk', runs(8), true)?.words.en).toBe(
        'rtk was used in 8 of 32 runs. All of them are counted.',
      )
    })
  })

  describe('when most runs did without the tool', () => {
    test('says in both languages how little the test can tell', () => {
      expect(toolUseOf('rtk', runs(8), true)?.hardly).toEqual({
        en: 'Claude had rtk in 32 sessions and used it in 8. All of them count, so this test says little about rtk itself.',
        'pt-br':
          'O Claude tinha o rtk em 32 sessões e usou em 8. Todas contam, então este teste diz pouco sobre o rtk em si.',
      })
    })

    test.each([0, 16, 32])('says no such thing when %d of 32 runs used it', (used) => {
      expect(toolUseOf('rtk', runs(used), true)?.hardly).toBeUndefined()
    })
  })

  describe('when a person pasted what the tool had made', () => {
    test('says that every session had it, and not that nobody counted', () => {
      expect(toolUseOf('TOON', { pasted: true }, true)).toEqual({
        unused: false,
        words: {
          en: 'The text was pasted into every session.',
          'pt-br': 'O texto foi colado em todas as sessões.',
        },
      })
    })
  })

  describe('when nobody counted', () => {
    test('says so on a whole job', () => {
      expect(toolUseOf('rtk', {}, true)?.words.en).toBe('Use of the tool not counted')
    })

    test('says nothing on a test of pieces', () => {
      expect(toolUseOf('TOON', {}, false)).toBeUndefined()
    })
  })
})

describe('a published arm', () => {
  const read = parseCase(
    {
      id: 'whole-jobs',
      arms: [
        { name: 'tool', role: 'candidate', tool_runs: { used: 0, of: 32, where: 'rows' } },
        { name: 'text', role: 'candidate', pasted: 'a-case/a-side' },
      ],
    },
    () => 'tool',
  )

  test('keeps the count of the runs that used the tool', () => {
    expect(neverUsed(read?.arms[0] ?? {})).toBe(true)
  })

  test('keeps whether its text was pasted', () => {
    expect(read?.arms.map(({ pasted }) => pasted)).toEqual([undefined, true])
  })
})
