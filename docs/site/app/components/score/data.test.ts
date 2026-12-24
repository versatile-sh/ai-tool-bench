import { describe, expect, test } from 'bun:test'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { report } from '../../../src/data/report.server.ts'
import { typicalWords, type Typical } from '../../../src/data/typical.ts'
import { percent } from '../../../src/format.ts'
import { TASKS, TYPICAL } from '../../../src/i18n/asked.ts'
import { dataRoot } from '../../../src/root.ts'
import type { Words } from '../../../src/data/status.ts'
import { races } from '../vxc/data.server.ts'
import { TYPICAL_REPOSITORY } from '../vxc/words.ts'
import { COUNTED } from '../../../src/data/answers.ts'
import { evalList } from '../../../src/data/evals.server.ts'
import { suiteData } from '../../../src/data/store.server.ts'
import { KINDS } from '../../../src/i18n/asked.ts'
import { suites } from '../../../src/suites.ts'
import { isFilled } from '../../../src/data/scorecard.ts'
import { briefScoreOf, scoreOf, worstOf } from './data.server.ts'

const scored = evalList().flatMap((meta) => {
  const score = briefScoreOf(meta.id, meta.tool)
  return score ? [{ name: `${meta.tool}/${meta.id}`, score }] : []
})

const silent = scored.filter(({ score }) => !score.card.model)

describe('every published test', () => {
  test('has words for every kind of fact that a case counts', () => {
    const kinds = suites.flatMap((suite) =>
      [...suiteData(suite).facts.values()].flatMap((items) =>
        [...items.values()].flatMap((patterns) => patterns.map(([kind]) => kind)),
      ),
    )
    expect([...new Set(kinds)].filter((kind) => kind !== '' && !KINDS[kind])).toEqual([])
  })

  test('has right answers only where a model answered', () => {
    const wrong = silent.filter(({ score }) =>
      score.card.rows.some((row) => isFilled(row) && ['right', 'factsAnswer'].includes(row.id)),
    )
    expect(wrong.map(({ name }) => name)).toEqual([])
    expect(silent.filter(({ score }) => score.answer?.failed).map(({ name }) => name)).toEqual([])
  })

  test('names every check that stands beside the ten measures', () => {
    const names = silent.flatMap(({ score }) => score.card.beside.map((check) => check.name))
    expect(names.filter((name) => !COUNTED[name])).toEqual([])
  })
})

type Standing = { arm: string; scores: Record<string, { change_pct?: number; ci95_pct?: number[] }> }

const published = (id: string, arm: string, metric: string): string[] => {
  const file: { standings: Standing[] } = JSON.parse(
    readFileSync(join(dataRoot(), 'results', `${id}.json`), 'utf8'),
  )
  const { change_pct: change, ci95_pct: range = [] } =
    file.standings.find((standing) => standing.arm === arm)?.scores[metric] ?? {}
  return [change, ...range].flatMap((value) => (value === undefined ? [] : [percent('en', value)]))
}

const said = (noun: Words, of: Typical): string[] => typicalWords('en', noun, of).match(/[+-]?[\d.]+%/g) ?? []

const judged = evalList().flatMap((meta) => {
  const { answer, task, unused } = briefScoreOf(meta.id, meta.tool) ?? {}
  if (!answer || !task || unused) return []
  const { main, deciding } = report(meta)
  const metric = main.lines[0]?.measures[deciding]?.metric ?? ''
  return [{ id: meta.id, noun: TYPICAL[task.items.en], answer, arm: main.arm, metric }]
})

describe('the line under a headline', () => {
  test('has a noun for the items of every test, also before it has a result', () => {
    const missing = Object.entries(TASKS).filter(([, { items }]) => !TYPICAL[items.en])
    expect(missing.map(([id]) => id)).toEqual([])
  })

  test('is the typical change of the results file with its range', () => {
    const shown = judged.map(({ id, noun, answer }) => [id, noun && said(noun, answer)])
    expect(shown).toEqual(judged.map(({ id, arm, metric }) => [id, published(id, arm, metric)]))
  })

  test('is the same on the page of vxc, for time and for memory', () => {
    const shown = races().flatMap(({ id, time, memory }) =>
      [time, memory].map((reading) => [id, said(TYPICAL_REPOSITORY, reading)]),
    )
    expect(shown).toEqual(
      races().flatMap(({ id, time, memory }) =>
        [time, memory].map((reading) => [id, published(`vxc-lint-${id}`, 'vxc', reading.metric)]),
      ),
    )
  })
})

const flat = (text: string): string => text.replace(/\s+/g, ' ').trim()

type Sent = Record<string, { requests?: { text: string }[] }>

const sentBy = (id: string): Sent => {
  const path = join(dataRoot(), 'cases', id, 'recording.json')
  if (!existsSync(path)) return {}
  const file: { tasks?: Sent } = JSON.parse(readFileSync(path, 'utf8'))
  return file.tasks ?? {}
}

describe('the request beside each job', () => {
  test('is the shortest way that the recording of the test sent, on one line', () => {
    for (const meta of evalList()) {
      const sent = meta.model ? sentBy(meta.id) : {}
      for (const proof of scoreOf(meta)?.proofs ?? []) {
        const texts = (sent[proof.id]?.requests ?? []).map(({ text }) => flat(text))
        if (texts.length === 0) continue
        expect(texts).toContain(proof.asked!.short)
        expect(proof.asked!.short.length).toBe(Math.min(...texts.map(({ length }) => length)))
        expect(proof.asked!.all.map(flat).toSorted()).toEqual(texts.toSorted())
      }
    }
  })
})

const passedOf5 = (passed: number) => ({ passed, total: 5, pct: 20 * passed })

describe('the project that lost the most right answers', () => {
  const largestLoss = { name: 'multer', reference: passedOf5(5), candidate: passedOf5(3) }
  const check = (name: string, lost?: typeof largestLoss) => ({
    name,
    reference: passedOf5(5),
    candidate: passedOf5(lost ? 3 : 5),
    difference: lost ? -40 : 0,
    verdict: 'not proven' as const,
    ...(lost && { largestLoss: lost }),
  })
  const worst = (...outcomes: ReturnType<typeof check>[]) =>
    worstOf([{ arm: 'tool', against: 'plain', outcomes }], ['plain', 'tool'])

  test('is the one that the check of right answers names', () => {
    expect(worst(check('right answer', largestLoss))).toEqual(largestLoss)
  })

  test('is taken from the facts where a test has no check of right answers', () => {
    expect(worst(check('facts kept', largestLoss))).toEqual(largestLoss)
  })

  test('is none where only a check beside the answer lost something', () => {
    expect(
      worst(check('right answer'), check('nothing false beside the answer', largestLoss)),
    ).toBeUndefined()
  })
})
