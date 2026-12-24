import { describe, expect, test } from 'bun:test'
import type { Comparison, Pass, Verdict } from '../../../src/data/model.ts'
import { shortOf, valueOf } from './result-words.ts'
import { failuresIn, findingOf, ordered, OTHER, toneIn, type Job } from './result.ts'

const MAIN = 'words left'
const PROMISE = { wins: 11, of: 12 }

const PASS: Pass = { passed: 48, total: 60, pct: 80, totalOnly: false }

const pairOf = (verdict: Verdict, better: number, worse: number, right?: 'worse'): Comparison => ({
  arm: 'skill',
  against: 'alone',
  metrics: { [MAIN]: { n: 12, dropped: 0, verdict, better, worse } },
  outcomes: right
    ? [{ name: 'right answer', reference: PASS, candidate: PASS, difference: -20, verdict: right }]
    : [],
  groups: [],
})

describe('the verdict on a skill', () => {
  test('is better, worse, the same or open, as the engine says it', () => {
    expect(findingOf(pairOf('improves', 12, 0), MAIN, PROMISE)).toBe('better')
    expect(findingOf(pairOf('worsens', 0, 12), MAIN, PROMISE)).toBe('worse')
    expect(findingOf(pairOf('no change', 0, 0), MAIN, PROMISE)).toBe('same')
    expect(findingOf(pairOf('not proven', 9, 3), MAIN, PROMISE)).toBe('open')
  })

  test('stays open when fewer jobs are better than the page promised, but a loss needs no promise', () => {
    expect(findingOf(pairOf('improves', 10, 2), MAIN, PROMISE)).toBe('open')
    expect(findingOf(pairOf('improves', 11, 1), MAIN, PROMISE)).toBe('better')
    expect(findingOf(pairOf('improves', 10, 2), MAIN)).toBe('better')
    expect(findingOf(pairOf('worsens', 2, 10), MAIN, PROMISE)).toBe('worse')
  })

  test('puts right answers before every gain', () => {
    expect(findingOf(pairOf('improves', 12, 0, 'worse'), MAIN, PROMISE)).toBe('caught')
    expect(findingOf(pairOf('not proven', 6, 6, 'worse'), MAIN, PROMISE)).toBe('worse')
  })
})

const tried = (job: string, side: 'alone' | 'skill', ...failed: string[]) => ({ job, side, failed })

const known = (check: string) => check === 'every fact is kept'

describe('what went wrong more often with the skill', () => {
  test('names the job in which it happened the most', () => {
    const sessions = [
      tried('a', 'skill', 'every fact is kept'),
      tried('b', 'skill', 'every fact is kept'),
      tried('b', 'skill', 'every fact is kept'),
      tried('a', 'alone', 'every fact is kept'),
      tried('b', 'alone'),
    ]
    expect(failuresIn(sessions, known)).toEqual([
      { check: 'every fact is kept', skill: 3, alone: 1, of: 3, worst: 'b' },
    ])
  })

  test('is silent when Claude alone was wrong as often, and joins the checks that have no words', () => {
    expect(failuresIn([tried('a', 'skill', 'x'), tried('a', 'alone', 'x')], known)).toEqual([])
    expect(failuresIn([tried('a', 'skill', 'x', 'y'), tried('a', 'alone')], known)).toEqual([
      { check: OTHER, skill: 1, alone: 0, of: 1, worst: 'a' },
    ])
  })

  test('says one try and several tries in both languages', () => {
    const one = { check: 'every fact is kept', skill: 1, alone: 0, of: 1, worst: 'a' }
    expect(shortOf('en', one)).toBe('A fact got lost.')
    expect(shortOf('pt-br', { ...one, skill: 2, of: 5 })).toBe('Um fato se perdeu em 2 de 5 vezes.')
  })
})

const job = (id: string, alone: number, skill: number, failures: Job['failures'] = []): Job => ({
  id,
  counts: {},
  values: { alone, sentence: alone, skill },
  passed: {},
  failures,
})

describe('the list of the texts', () => {
  test('starts with the example, then what went wrong, then the largest difference', () => {
    const lost = job('lost', 4, 4)
    lost.passed = { alone: { passed: 1, total: 1 }, skill: { passed: 0, total: 1 } }
    const jobs = [job('small', 4, 3), job('large', 40, 3), lost, job('example', 0, 0)]
    expect(ordered(jobs, 'example').map(({ id }) => id)).toEqual(['example', 'lost', 'large', 'small'])
  })

  test('is green for fewer, red for more, and has no colour for the same', () => {
    expect(toneIn(job('a', 4, 3), 'skill', 'lower')).toBe('good')
    expect(toneIn(job('a', 4, 5), 'skill', 'lower')).toBe('bad')
    expect(toneIn(job('a', 4, 5), 'skill', 'higher')).toBe('good')
    expect(toneIn(job('a', 4, 4.01), 'skill', 'lower')).toBeUndefined()
  })

  test('is a catch where the skill has fewer right tries in the same job', () => {
    const [alone, skill] = [{ ...PASS }, { ...PASS, passed: 40 }]
    const missed: Job = { ...job('a', 4, 3), passed: { alone, sentence: alone, skill } }
    expect(toneIn(missed, 'skill', 'lower')).toBe('mid')
    expect(toneIn(missed, 'sentence', 'lower')).not.toBe('mid')
  })

  test('calls only everything 100% and only nothing 0%', () => {
    expect([100, 99.98, 0.02, 0].map((value) => valueOf('en', 'share', value))).toEqual([
      '100%',
      '99.9%',
      '0.1%',
      '0%',
    ])
    expect(valueOf('pt-br', 'price', 0.1126)).toBe('US$ 0,113')
  })
})
