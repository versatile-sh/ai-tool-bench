import { describe, expect, test } from 'bun:test'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse as parseToml } from 'smol-toml'
import { declaredOf } from '../data/declared.ts'
import { dataRoot } from '../root.ts'
import { standsApart } from '../data/per-tool.ts'
import { missingOf, unnamedOf } from '../data/ready.ts'
import { caseFiles, caseSentences, readCases } from '../data/store.server.ts'
import { allSuites, suites } from '../suites.ts'
import { TASKS } from './asked.ts'
import { BRIEFS } from './briefs.ts'
import { portugueseOf } from './portuguese.ts'

const published = () => allSuites.flatMap((suite) => readCases(suite).map((entry) => ({ suite, entry })))

describe('every case file', () => {
  test('has the Portuguese of each sentence, so a new result is never hidden for lack of it', () => {
    const missing = allSuites.flatMap((suite) =>
      caseSentences(suite).filter((sentence) => !portugueseOf(sentence)),
    )

    expect(missing).toEqual([])
  })

  test('has a short name and words for each side and measure, before its result arrives', () => {
    const missing = allSuites.flatMap((suite) =>
      caseFiles(suite).flatMap(([id, declared]) => {
        const nameless = id in suite.evals ? [] : ['a short name for the eval']
        return [...nameless, ...unnamedOf(suite, declared)].map((what) => `${id}: ${what}`)
      }),
    )

    expect(missing).toEqual([])
  })
})

/** The declarations of recordings that are not published yet, where the data holds them. */
const coming = (): string[] =>
  ['sessions', 'sessions/reading/cases'].flatMap((folder) => {
    const path = join(dataRoot(), folder)
    if (!existsSync(path)) return []
    const names = readdirSync(path).filter((name) =>
      folder === 'sessions' ? name.endsWith('case.toml') : name.endsWith('.toml'),
    )
    return names.map((name) => `${folder}/${name}`)
  })

describe('every declaration of a coming recording', () => {
  test('has the words a reader needs, so its result shows on the day it arrives', () => {
    const missing = coming().flatMap((file) => {
      const written = parseToml(readFileSync(join(dataRoot(), file), 'utf8'))
      if (standsApart(written)) return []
      const declared = declaredOf(written)
      const { id } = written
      const named = typeof id === 'string' && id in suites[0]!.evals
      const nameless = named ? [] : ['a short name for the eval']
      const unwritten = [
        ...(typeof id === 'string' && id in BRIEFS ? [] : ['the short words of the test']),
        ...(typeof id === 'string' && id in TASKS ? [] : ['the words for one example']),
      ]
      const untold = declared.sentences.filter((sentence) => !portugueseOf(sentence))
      return [...nameless, ...unwritten, ...unnamedOf(suites[0]!, declared), ...untold].map(
        (what) => `${file}: ${what}`,
      )
    })

    expect(missing).toEqual([])
  })
})

describe('every published case', () => {
  test('has result files to read', () => {
    expect(published().length).toBeGreaterThan(0)
  })

  test('has the names, the meaning of quality and the Portuguese a reader needs', () => {
    const missing = published().flatMap(({ suite, entry }) =>
      missingOf(suite, entry).map((what) => `${entry.id}: ${what}`),
    )

    expect(missing).toEqual([])
  })
})
