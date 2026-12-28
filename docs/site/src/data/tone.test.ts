import { describe, expect, test } from 'bun:test'
import {
  answerOf,
  METRICS,
  scorecard,
  type Answer,
  type Checked,
  type Filled,
  type Measured,
} from './scorecard.ts'
import { toneOf, toneOfProof, toneOfRow } from './tone.ts'

const answer = (change: number, more: Partial<Answer> = {}): Answer => ({
  main: 'price',
  change,
  proven: true,
  failed: false,
  lost: false,
  ...more,
})

const page = { en: 'text without tags', 'pt-br': 'texto sem tags' }

describe('the colour of a result', () => {
  test('is grey only without any result', () => {
    expect(toneOf(undefined)).toEqual({ tone: 'none', catch: false })
  })

  test('is green where it is proven cheaper and the work stays as good', () => {
    expect(toneOf(answer(-40))).toEqual({ tone: 'good', catch: false })
  })

  test('is yellow where it is proven cheaper and something is lost, however little', () => {
    expect(toneOf(answer(-14, { lost: true, loss: 0.005, doubt: true }))).toEqual({
      tone: 'even',
      catch: false,
      lossy: true,
    })
  })

  test.each<[string, Partial<Answer>]>([
    ['it is early to say that the work stays as good', { waiting: true, doubt: true }],
    ['a simpler way shortens more', { simpler: { name: page, more: true } }],
  ])('is green with a catch where %s', (_, more) => {
    expect(toneOf(answer(-14, more))).toEqual({ tone: 'good', catch: true })
  })

  test('is red where it is proven dearer, also when more jobs come out right', () => {
    expect(toneOf(answer(19))).toEqual({ tone: 'bad', catch: false })
  })

  test('is red where a saving goes with fewer right answers', () => {
    expect(toneOf(answer(-40, { fewer: true, doubt: true })).tone).toBe('bad')
    expect(toneOf(answer(-40, { spoiled: true, doubt: true })).tone).toBe('bad')
  })

  test('is red where more jobs fail beyond chance, whatever the price', () => {
    expect(toneOf(answer(-3, { proven: false, failed: true, spoiled: true })).tone).toBe('bad')
  })

  test('is yellow where the price may be chance or changes by less than one per cent', () => {
    expect(toneOf(answer(-22, { proven: false }))).toEqual({ tone: 'even', catch: false })
    expect(toneOf(answer(2.4, { proven: false, fewer: true })).tone).toBe('even')
    expect(toneOf(answer(0.4)).tone).toBe('even')
  })
})

const row = (without: number, own: number, more: Partial<Filled> = {}): Filled => ({
  id: 'price',
  sides: [{ value: without }, { value: own }],
  mark: own < without ? 'better' : 'worse',
  proven: true,
  ...more,
})

const facts = (without: number, own: number) => toneOfRow(row(without, own, { mark: 'worse' }))

describe('the colour of one measure', () => {
  test('is green for a proven gain and red for a proven loss', () => {
    expect(toneOfRow(row(0.2, 0.1))).toBe('good')
    expect(toneOfRow(row(0.1, 0.2))).toBe('bad')
  })

  test('follows the same border for the facts of a text', () => {
    expect([facts(3013, 3006), facts(695, 641)]).toEqual([undefined, 'bad'])
  })

  test('is missing for chance, for a trifle and for a gain of a side whose work got worse', () => {
    expect(toneOfRow(row(0.2, 0.1, { proven: false }))).toBeUndefined()
    expect(toneOfRow(row(1000, 991))).toBeUndefined()
    expect(toneOfRow(row(0.2, 0.1, { doubt: true }))).toBeUndefined()
  })
})

const text = (change: number, own: number) =>
  toneOfProof({
    id: 'text',
    job: 'text',
    value: [100, 100 + change],
    change,
    kept: [20, own],
    wanted: 20,
  })

describe('the colour of one example', () => {
  test('is green only while a shorter text loses nothing', () => {
    expect([text(-40, 20), text(-40, 19), text(-40, 15)]).toEqual(['good', 'even', 'even'])
  })

  test('is red for a longer text and yellow for a trifle', () => {
    expect([text(40, 15), text(-0.4, 15)]).toEqual(['bad', 'even'])
  })
})

const checked = (without: number, own: number, more: Partial<Checked> = {}): Checked => ({
  sides: [
    { passed: without, total: 100, pct: without },
    { passed: own, total: 100, pct: own },
  ],
  verdict: 'held',
  ...more,
})

const jobs = (right: Checked): Measured => ({
  model: true,
  right,
  mean: (metric, side) => (metric === METRICS.price ? [0.2, 0.1][side] : undefined),
  compared: (metric) => (metric === METRICS.price ? { verdict: 'improves', typical: -50 } : undefined),
})

const toneWith = (right: Checked) => toneOf(answerOf(scorecard(jobs(right))))

describe('fewer right answers', () => {
  test('take the green from a saving unless the check holds them', () => {
    expect(toneWith(checked(90, 89)).tone).toBe('good')
    expect(toneWith(checked(90, 70, { verdict: 'worse' })).tone).toBe('bad')
    expect(toneWith(checked(90, 84, { verdict: 'not proven' })).tone).toBe('bad')
  })

  test('are judged by the numbers of the check itself in a first part', () => {
    expect(toneWith(checked(90, 89, { verdict: 'not proven', alone: 'held' }))).toEqual({
      tone: 'good',
      catch: true,
    })
    expect(toneWith(checked(90, 70, { verdict: 'not proven', alone: 'worse' })).tone).toBe('bad')
  })
})
