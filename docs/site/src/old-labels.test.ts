import { Glob } from 'bun'
import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { explains, oldLabelIn } from './old-labels.ts'

const SITE = join(import.meta.dir, '..')

/** The files whose words explain the method, or name the values that the results hold. */
const METHOD = /\.test\.tsx?$|^app\/components\/how\/|^src\/machine\/|^src\/old-labels\.ts$/

/** What the results themselves say, which code compares and nobody reads. */
const VALUES = new Set([
  'not proven',
  'unproven',
  'too few to tell',
  'no data',
  'not proven that nothing is lost',
])

const TEXT = /'((?:[^'\\\n]|\\.)*)'(?!:)|"((?:[^"\\\n]|\\.)*)"|`((?:[^`\\\n]|\\.)*)`/g

/** Every text of a file that can reach a reader: its strings and its templates, and no comment and no key. */
const textsOf = (file: string): string[] =>
  [
    ...readFileSync(join(SITE, file), 'utf8')
      .replaceAll(/\/\*[^]*?\*\//g, '')
      .matchAll(TEXT),
  ].flatMap(([, ...texts]) => texts.filter(Boolean))

describe('the labels that hid what a test found', () => {
  test('are known in both languages', () => {
    for (const text of [
      'Not proven: 18% more expensive',
      'Saves, quality not proven',
      'No proven saving',
      'Too few items to tell',
      'Waits for a last proof',
      'No result yet',
      'Não comprovado',
      'Economia sem prova',
      'Nenhuma economia comprovada',
      'Ainda não há resultado',
    ])
      expect([text, oldLabelIn(text)]).not.toEqual([text, undefined])
  })

  test('are not the words that took their place, nor a proven result', () => {
    for (const text of [
      'No clear difference',
      'Probably saves',
      'Too few tests to say',
      'Not tested yet',
      'Sem diferença clara',
      'Provavelmente economiza',
      'Ainda sem teste',
      '14% menos comprovado',
      'proven on 60 jobs',
    ])
      expect(oldLabelIn(text)).toBeUndefined()
  })

  test('stand in no text of a page, apart from the method', () => {
    const files = ['app', 'src'].flatMap((folder) =>
      [...new Glob(`${folder}/**/*.{ts,tsx}`).scanSync(SITE)].filter((file) => !METHOD.test(file)),
    )
    expect(files.length).toBeGreaterThan(100)
    const found = files.flatMap((file) =>
      textsOf(file).flatMap((text) =>
        VALUES.has(text) ? [] : oldLabelIn(text) ? [`${file}: ${text.trim().slice(0, 120)}`] : [],
      ),
    )
    expect(found).toEqual([])
  })
})

describe('the pages of the method', () => {
  test('are the only ones that may explain a technical word', () => {
    expect(['/how', '/how/numbers', '/pt-br/how/fair'].map(explains)).toEqual([true, true, true])
    expect(['/', '/pt-br', '/ai/rtk', '/best', '/however'].map(explains)).toEqual([
      false,
      false,
      false,
      false,
      false,
    ])
  })
})
