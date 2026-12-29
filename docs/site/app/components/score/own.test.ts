import { describe, expect, test } from 'bun:test'
import { evalList, type Eval } from '../../../src/data/evals.server.ts'
import { asOftenRight, isOurs } from '../../../src/data/own.ts'
import { report } from '../../../src/data/report.server.ts'
import {
  answerOf,
  METRICS,
  scorecard,
  withDoubt,
  isFilled,
  type Checked,
} from '../../../src/data/scorecard.ts'
import { situationOf } from '../../../src/data/situation.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import { isStrict, toneOf, toneOfRow, type Tone } from '../../../src/data/tone.ts'
import { verdictOf } from '../../../src/machine/verdict.server.ts'
import { suiteById } from '../../../src/suites.ts'
import { choiceRows } from '../best/data.server.ts'
import { homeData } from '../home/data.server.ts'
import { digestOf } from '../summary/data.server.ts'
import { wholes } from '../whole/data.server.ts'
import { ENDINGS } from '../whole/words.ts'
import { answerOfSide, briefScoreOf } from './data.server.ts'

const right = (without: number, own: number, verdict: Checked['verdict'] = 'held', total = 138): Checked => ({
  sides: [
    { passed: without, total: 138, pct: (100 * without) / 138 },
    { passed: own, total, pct: (100 * own) / total },
  ],
  verdict,
})

const cardOf = (ours: boolean, check: Checked) =>
  scorecard({
    model: true,
    ours,
    right: check,
    mean: (metric, side) => (metric === METRICS.price ? [0.1, 0.058][side] : undefined),
    compared: (metric) => (metric === METRICS.price ? { verdict: 'improves', typical: -42 } : undefined),
  })

const judged = (ours: boolean, check: Checked) => answerOf(cardOf(ours, check))!

describe('a cheaper way of our own', () => {
  test('is yellow with one right job fewer, where the same result of another tool is green', () => {
    expect(toneOf(judged(true, right(138, 137)))).toEqual({ tone: 'even', catch: false })
    expect(situationOf(judged(true, right(138, 137)))).toBe('saves, work open')
    expect(toneOf(judged(false, right(138, 137))).tone).toBe('good')
  })

  test('is yellow where the two sides have not the same number of checked jobs', () => {
    expect(toneOf(judged(true, right(137, 137, 'held', 137))).tone).toBe('even')
  })

  test('is green with as many right jobs or more', () => {
    expect(toneOf(judged(true, right(137, 137))).tone).toBe('good')
    expect(toneOf(judged(true, right(136, 137))).tone).toBe('good')
  })

  test('stays red where the check does not hold the fewer right jobs', () => {
    expect(toneOf(judged(true, right(138, 120, 'not proven'))).tone).toBe('bad')
  })

  test('has no green price beside its yellow verdict', () => {
    const rows = withDoubt(cardOf(true, right(138, 137))).rows.filter(isFilled)
    expect(rows.flatMap((row) => toneOfRow(row) ?? [])).not.toContain('good')
  })
})

type Published = { meta: Eval; arm: string; fewer: boolean; tone: Tone }

/** Every published result of whole jobs with a side of ours, judged by the page of its own test. */
const published = (): Published[] =>
  evalList().flatMap((meta): Published[] => {
    const suite = suiteById(meta.suite)
    const entry = suite && caseOf(suite, meta.id, meta.tool)
    if (!suite || !entry) return []
    const { base, main, other } = report(meta)
    return [main, ...other].flatMap(({ arm }): Published[] => {
      const answer = arm === main.arm ? briefScoreOf(meta.id, meta.tool)?.answer : answerOfSide(meta, arm)
      const check = entry.comparisons.find((one) => one.arm === arm && one.against === base.arm)?.outcomes[0]
      if (!isOurs(suite.own, entry, arm) || answer?.main !== 'price' || !check) return []
      return [
        { meta, arm, fewer: !asOftenRight(check.reference, check.candidate), tone: toneOf(answer).tone },
      ]
    })
  })

describe('our published results', () => {
  const ours = published()

  test('are found, those of every program of ours', () => {
    expect(ours.map(({ meta, arm }) => `${meta.id} ${arm}`)).toEqual(
      expect.arrayContaining(['overall setsuzoku', 'small-start gentle', 'work-web-page page']),
    )
  })

  test('are never green with fewer right jobs', () => {
    expect(ours.filter(({ fewer, tone }) => fewer && tone === 'good')).toEqual([])
  })

  test('have one colour on every page', () => {
    const choices = [...choiceRows().values()]
    const listed = homeData().tools
    const others = ours.flatMap(({ meta, arm, fewer, tone }) => {
      const name = `${meta.id} ${arm}`
      const main = report(meta).main.arm === arm
      const list = digestOf(meta.suite, meta.tool)?.sides.find(({ id }) => id === meta.id)?.list
      const whole = wholes().find(({ id }) => id === meta.id && main)
      const home = main ? listed.filter((one) => one.test === meta.id && one.tool === meta.tool) : []
      const program = main ? verdictOf(meta.id, meta.tool).tone : undefined
      return [
        { at: 'summary', tone: list?.find((way) => way.arm === arm)?.tone },
        { at: 'program', tone: program },
        { at: 'card', tone: whole && ENDINGS[whole.ending].tone },
        ...home.map((one) => ({ at: 'home', tone: one.tone })),
        ...choices
          .filter(({ choice }) => choice.test === meta.id && choice.side === arm && fewer)
          .map((one) => ({ at: 'choices', tone: one.toned.tone })),
      ].flatMap((one) => (one.tone && one.tone !== tone ? [{ name, page: tone, ...one }] : []))
    })
    expect(others).toEqual([])
  })

  test('say where the stricter rule made them yellow', () => {
    const overall = evalList().find(({ id }) => id === 'overall')!
    expect(isStrict(briefScoreOf('overall', overall.tool)?.answer)).toBe(true)
    expect(wholes().find(({ id }) => id === 'overall')?.strict).toBe(true)
  })
})
