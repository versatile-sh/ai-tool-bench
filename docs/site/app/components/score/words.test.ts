import { describe, expect, test } from 'bun:test'
import { shareLost } from '../../../src/data/loss.ts'
import type { Proof } from '../../../src/data/proofs.ts'
import { isFilled, type Answer, type Filled } from '../../../src/data/scorecard.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { TASKS } from '../../../src/i18n/asked.ts'
import { entries } from '../results/list.server.ts'
import { leadOf, type Voice } from '../results/words.ts'
import { briefScoreOf } from './data.server.ts'
import { averageOf, jobOf } from './job-cells.tsx'
import { toneOfChange } from './proofs.tsx'
import { headlineOf, lossWords, rowTone, sentence, sentenceOf, shortOf, toneOf } from './words.ts'

const saving = (change: number, loss: number): Answer => ({
  pays: 'catch',
  main: 'read',
  change,
  proven: true,
  failed: false,
  lost: loss > 0,
  ...(loss > 0 && { loss }),
})

const said = (change: number, loss: number, kept: string): string =>
  sentence(sentenceOf('en', saving(change, loss), kept))

const reasoned = (values: [number, number], proven: boolean): Filled => ({
  id: 'reasoned',
  sides: [{ value: values[0] }, { value: values[1] }],
  mark: values[1] > values[0] ? 'worse' : 'better',
  proven,
})

describe('the average of all jobs', () => {
  test('has a colour and a word when the difference is more than chance', () => {
    expect(averageOf('en', 'reasoned', [reasoned([400, 300], true)])).toEqual({
      without: '400',
      own: '300',
      difference: '-25.0%',
      tone: 'good',
      judged: 'better',
    })
  })

  test('has no colour and no word while the difference may be chance', () => {
    const average = averageOf('pt-br', 'reasoned', [reasoned([400, 500], false)])
    expect([average?.difference, average?.tone, average?.judged]).toEqual(['+25,0%', undefined, undefined])
  })

  test('is missing for a measure that nobody took', () => {
    expect(averageOf('en', 'total', [{ id: 'total', why: 'not recorded' }])).toBeUndefined()
  })
})

const job = (passed: [number, number]): Proof => ({
  id: 'job',
  job: 'job',
  value: [100, 80],
  change: -20,
  right: [
    { passed: passed[0], total: 5 },
    { passed: passed[1], total: 5 },
  ],
})

const toneOfJob = (passed: [number, number], doubt: boolean) => jobOf('en', 'price', job(passed), doubt)?.tone

describe('one job', () => {
  test('is a gain when it costs less and as many runs come out right', () => {
    expect([toneOfJob([4, 4], false), toneOfJob([4, 5], false)]).toEqual(['good', 'good'])
  })

  test('is a catch when fewer runs come out right, or when the test does not hold its quality', () => {
    expect([toneOfJob([4, 3], false), toneOfJob([4, 4], true)]).toEqual(['mid', 'mid'])
  })
})

describe('one text', () => {
  test('is a gain only when nothing of it is lost', () => {
    const lost: Proof['lost'] = [['names', 2, 9]]
    expect([
      toneOfChange({ change: -40 }),
      toneOfChange({ change: -40, lost: [] }),
      toneOfChange({ change: -40, lost }),
      toneOfChange({ change: 40, lost }),
      toneOfChange({ change: -0.4, lost }),
    ]).toEqual(['good', 'good', 'mid', 'bad', undefined])
  })
})

describe('the answer of a test', () => {
  test('keeps the verdict of a change of one per cent or more', () => {
    expect(headlineOf(saving(-1, 0.25)).en).toBe('With a catch')
    expect(said(-30, 0.25, 'names')).toBe('30% less to read, but 1 in 4 names are lost.')
  })

  test('says that almost nothing changes below one per cent', () => {
    expect(headlineOf(saving(-0.6, 0.0006)).en).toBe('Almost no change')
    expect(said(-0.6, 0.0006, 'lines')).toBe('0.6% less to read, and almost all lines stay.')
  })

  test('gives no colour below one per cent', () => {
    expect([toneOf(saving(-0.6, 0)), toneOf(saving(0.9, 0)), toneOf(saving(-1, 0))]).toEqual([
      undefined,
      undefined,
      'better',
    ])
    const row: Filled = {
      id: 'factsRead',
      sides: [{ value: 4819 }, { value: 4816 }],
      mark: 'worse',
      proven: true,
    }
    expect(rowTone(row)).toBeUndefined()
    expect(rowTone({ ...row, sides: [{ value: 695 }, { value: 641 }] })).toBe('worse')
  })

  test('is green only while the quality is held', () => {
    const doubtful: Answer = { ...saving(-26, 0), doubt: true }
    expect([toneOf(saving(-26, 0)), toneOf(doubtful), toneOf({ ...doubtful, change: 26 })]).toEqual([
      'better',
      'mid',
      'worse',
    ])
    expect([
      rowTone(reasoned([400, 300], true)),
      rowTone({ ...reasoned([400, 300], true), doubt: true }),
    ]).toEqual(['better', 'mid'])
    expect(rowTone({ ...reasoned([300, 400], true), doubt: true })).toBe('worse')
  })

  test('words a loss by its size', () => {
    expect(said(-70, 0.011, 'titles and links')).toBe(
      '70% less to read, and almost all titles and links stay.',
    )
    expect(said(-92, 0.078, 'names')).toBe('92% less to read, but some names are lost.')
    expect(said(56, 0.366, 'changed lines')).toBe('56% more to read, and 1 in 3 changed lines are lost.')
  })
})

const LANGUAGE_IDS: LanguageId[] = ['en', 'pt-br']

const speechOf = (language: LanguageId): Voice => ({
  language,
  t: (en, pt) => (language === 'en' ? en : pt),
})

const losing = entries().flatMap((entry) => {
  const score = briefScoreOf(entry.test, entry.tool)
  const facts = score?.card.rows.filter(isFilled).find((row) => row.id === 'factsRead')
  const loss = facts ? shareLost(...facts.sides) : 0
  if (!score?.answer || loss === 0) return []
  const mayBeChance = score.answer.main === 'price' && !score.answer.lost
  return mayBeChance ? [] : [{ entry, answer: score.answer, loss }]
})

describe.skipIf(losing.length === 0)('every tool that loses something', () => {
  test.each(LANGUAGE_IDS)(
    'says it by its share in the list, on its page and on the home, in %s',
    (language) => {
      for (const { entry, answer, loss } of losing) {
        const kept = TASKS[entry.test]!.kept[language]
        const words = lossWords(language, loss, kept)
        expect(shortOf(language, answer, kept).after).toContain(words.short)
        expect(sentenceOf(language, answer, kept).after).toContain(words.said)
        expect(leadOf(entry, speechOf(language))).toContain(words.said)
      }
    },
  )
})
