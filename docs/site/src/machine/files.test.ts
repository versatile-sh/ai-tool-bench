import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { briefScoreOf, scoreOf } from '../../app/components/score/data.server.ts'
import { sentence, sentenceOf } from '../../app/components/score/words.ts'
import { evalList } from '../data/evals.server.ts'
import { isFilled } from '../data/scorecard.ts'
import { languages } from '../languages.ts'
import { suites } from '../suites.ts'
import { DATA, skillData, testData, toolData } from './address.ts'
import { fileAt } from './files.server.ts'
import { toolNames } from './index.server.ts'
import { skillLines } from './skill-file.server.ts'
import { toolFile } from './tool.server.ts'
import { trial } from './trial.ts'
import { faults } from './validate.ts'

type Found = Record<string, unknown>

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const isFound = (value: unknown): value is Found => typeof value === 'object' && value !== null

const read = (path: string): Found => {
  const parsed: unknown = JSON.parse(fileAt(path)?.body ?? 'null')
  if (!isFound(parsed)) throw new Error(`${path} holds nothing`)
  return parsed
}

const tests = evalList().map(({ id, tool }) => ({ id, tool, path: testData(tool, id) }))
const everyFile = [`${DATA}/index.json`]
  .concat(toolNames().map(toolData))
  .concat(tests.map(({ path }) => path))
  .concat(skillLines().map(({ name }) => skillData(name)))

const KINDS = { tools: 'tool', tests: 'test', skills: 'skill' }

/** The kind that a file has to name, by the folder that it stands in. */
const kindOf = (path: string): string =>
  Object.entries(KINDS).find(([folder]) => path.startsWith(`${DATA}/${folder}/`))?.[1] ?? 'index'

/** Every value inside a file, with its place. */
function walk(value: unknown, at = ''): [at: string, value: unknown][] {
  if (!isFound(value)) return [[at, value]]
  return Object.entries(value).flatMap(([name, entry]) => walk(entry, `${at}/${name}`))
}

describe('the files for programs', () => {
  let schema: Found

  beforeAll(() => {
    schema = read(`${DATA}/schema.json`)
  })

  test.each(everyFile)('%s keeps to the published schema', (path) => {
    expect(faults(read(path), schema).slice(0, 5)).toEqual([])
  })

  test.each(everyFile)('%s holds no empty value: what is missing says why', (path) => {
    const empty = walk(read(path)).filter(([, value]) => value === null || value === '')
    expect(empty).toEqual([])
  })

  test('no two of them have one address', () => {
    expect(everyFile.toSorted()).toEqual([...new Set(everyFile)].toSorted())
  })

  test('each names its own form, kind and version', () => {
    const { data_version: version } = read(`${DATA}/index.json`)
    for (const path of everyFile) {
      expect(read(path)).toMatchObject({ form: 'bench-data/1', kind: kindOf(path), data_version: version })
    }
  })

  test('there is a file for every tool, also for one without a result', () => {
    for (const tool of toolNames().filter((name) => !tests.some((one) => one.tool === name))) {
      const { answer, tests: own, not_measured: gaps } = read(toolData(tool))
      expect(answer).toMatchObject({ id: 'no-result' })
      expect(own).toEqual([])
      expect(gaps).not.toEqual([])
    }
  })

  test('every tool in the map and in the sitemap has a file', () => {
    expect(toolNames().filter((tool) => !toolFile(tool))).toEqual([])
  })

  test('an address that names nothing has no file', () => {
    for (const path of [
      'nothing.json',
      'tools/nothing.json',
      'skills/nothing.json',
      'skills/poteto/unslop.json',
      'tests/rtk/nothing.json',
      'tests/toon/rtk-scale.json',
    ])
      expect(fileAt(`${DATA}/${path}`)).toBeUndefined()
  })
})

describe('what a file says', () => {
  test.each(tests)('$id has every example with both sides', ({ path, id, tool }) => {
    const { examples, examples_count: count } = read(path)
    expect(Array.isArray(examples) && examples.length).toBe(Number(count))
    expect(count).toBe(evalList().find((one) => one.id === id && one.tool === tool)?.items)
  })

  test('is the sentence of the page', () => {
    for (const { id, tool, path } of tests) {
      const { answer, task, unused } = briefScoreOf(id, tool) ?? {}
      if (!answer || !task || unused) continue
      const said = read(path)['answer']
      for (const { id: language } of languages) {
        const words = sentence(sentenceOf(language, answer, task.kept[language]))
        expect(said).toMatchObject({ sentence: { [language]: expect.stringContaining(words) } })
      }
    }
  })

  test('speaks of money only with the change of the price', () => {
    const money = /cheaper|expensive|price|cost|barat[ao]|car[ao]\b|preço|custa/i
    for (const { id, tool, path } of tests) {
      const { answer, card } = briefScoreOf(id, tool) ?? {}
      const { sides: [without, own] = [] } =
        card?.rows.filter(isFilled).find((row) => row.id === answer?.main) ?? {}
      if (!answer || !without || !own) continue
      const { sentence: said } = Object(read(path)['answer'])
      expect([id, money.test(JSON.stringify(said))]).toEqual([id, answer.main === 'price'])
      expect(answer.change).toBeCloseTo(100 * (own.value / without.value - 1), 6)
    }
  })

  test('calls each example by the name that its row on the page has', () => {
    for (const meta of evalList()) {
      const { examples } = read(testData(meta.tool, meta.id))
      const named = new Map(
        (Array.isArray(examples) ? examples : []).filter(isFound).map(({ id, name }) => [id, name]),
      )
      for (const { id, job, asks } of scoreOf(meta)?.proofs ?? [])
        if (asks === undefined) expect(named.get(id)).toBe(job)
    }
  })

  test.each(tests)('$tool $id is the same in the tool, the test and the examples', ({ id, tool, path }) => {
    const { tests: own } = read(toolData(tool))
    const { results, examples } = read(path)
    const { numbers } = (Array.isArray(own) ? own : []).find((one: Found) => one['id'] === id)
    const main = (Array.isArray(results) ? results : []).find((one: Found) => one['main'])
    if (numbers.without_total === undefined) return
    const both = (Array.isArray(examples) ? examples : []).flatMap((example): [number, number][] => {
      const mine = example.with.find((other: Found) => other['side'] === numbers.side)
      const [before, after] = [example.without?.values?.[numbers.measure], mine?.values?.[numbers.measure]]
      return typeof before === 'number' && typeof after === 'number' ? [[before, after]] : []
    })
    const [without, own_total] = both.reduce((sum, pair) => [sum[0] + pair[0], sum[1] + pair[1]], [0, 0])
    expect(numbers.without_total).toBeCloseTo(without, 3)
    expect(numbers.with_total).toBeCloseTo(own_total, 3)
    expect(Math.abs(numbers.change_pct - 100 * (own_total / without - 1))).toBeLessThan(0.06)
    expect(main).toMatchObject({ side: numbers.side, against: numbers.against })
    expect(main.measures[0]).toMatchObject({ measure: numbers.measure, change_pct: numbers.change_pct })
  })
})

describe('a site without any result', () => {
  const { begin, end } = trial({})
  beforeAll(begin)
  afterAll(end)

  test('names only the tools that wait for a test, and each has a file', () => {
    expect(toolNames().toSorted()).toEqual(suites.flatMap(({ awaited }) => Object.keys(awaited)).toSorted())
    expect(toolNames().filter((tool) => !toolFile(tool))).toEqual([])
  })
})
