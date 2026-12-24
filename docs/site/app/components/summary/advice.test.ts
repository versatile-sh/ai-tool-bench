import { describe, expect, test } from 'bun:test'
import { adviceOf, type Fact } from './advice.ts'

const READ = 'read a web page'
const FIND = 'find files'
const COUNT = 'count lines'

const fact = (more: Partial<Fact>): Fact => ({ whole: false, change: -20, loses: false, ...more })
const text = (job: string, more: Partial<Fact> = {}) => fact({ job, tone: 'good', ...more })
const whole = (more: Partial<Fact> = {}) => fact({ job: READ, whole: true, pairs: 60, ...more })
const name = { en: 'JSON without spaces', 'pt-br': 'JSON sem espaços' }

describe('when to use a tool', () => {
  test('is where whole jobs got cheaper, whatever the length of a text says', () => {
    const { use } = adviceOf([
      text(COUNT, { allowed: true, change: -80 }),
      whole({ tone: 'good', change: -12 }),
    ])
    expect(use).toMatchObject({ kind: 'whole', jobs: [READ], change: -12 })
  })

  test('is a shorter text only where the rule of the benchmark allows it', () => {
    expect(adviceOf([text(COUNT, { allowed: true })]).use).toMatchObject({ kind: 'text', jobs: [COUNT] })
    expect(adviceOf([text(COUNT)]).use).toBeUndefined()
  })

  test('is never where something is lost', () => {
    expect(adviceOf([text(FIND, { allowed: true, loses: true })]).use).toBeUndefined()
    expect(adviceOf([whole({ tone: 'good', loses: true })]).use).toBeUndefined()
  })

  test('is never a saving whose quality is not proven, and that stays open', () => {
    const advice = adviceOf([whole({ tone: 'good', doubt: true, change: -13 })])
    expect(advice).toEqual({ open: { jobs: [READ], change: -13 } })
  })

  test('says that a first part is only a first part', () => {
    const first = { pairs: 30, of: 60 }
    expect(adviceOf([whole({ tone: 'good', doubt: true, first })]).use?.first).toEqual(first)
  })
})

describe('when to leave a tool', () => {
  test('is where whole jobs got dearer', () => {
    expect(adviceOf([whole({ tone: 'bad', change: 19 }), text(FIND, { loses: true })]).leave).toEqual({
      kind: 'dearer',
      jobs: [READ],
      change: 19,
    })
  })

  test('is where a text loses something, the shortest one first', () => {
    const { leave } = adviceOf([
      text(FIND, { loses: true, change: -30 }),
      text('list a folder', { loses: true, change: -60 }),
      text(COUNT, { allowed: true }),
    ])
    expect(leave).toMatchObject({ kind: 'loses', jobs: ['list a folder', FIND] })
  })

  test('is not decided by a text where whole jobs with the same use came to a result', () => {
    expect(adviceOf([whole({ tone: 'good' }), text(READ, { loses: true })]).leave).toBeUndefined()
  })

  test('is where a simpler way does as well', () => {
    const simpler = { name, better: false }
    expect(adviceOf([whole({ tone: 'good', simpler })]).leave).toEqual({ kind: 'simpler', ...simpler })
  })

  test('is for whoever wants to save money when a complete recording shows no saving', () => {
    expect(adviceOf([whole()]).leave).toEqual({ kind: 'nothing', pairs: 60 })
  })

  test('names the kind of work without a saving where another kind has one', () => {
    const when = { en: 'the AI works alone', 'pt-br': 'a IA trabalha sozinha' }
    const none = whole({ job: FIND, when })
    expect(adviceOf([whole({ tone: 'good' }), none]).leave).toEqual({ kind: 'nothing', pairs: 60, when })
    expect(adviceOf([none]).leave).toEqual({ kind: 'nothing', pairs: 60 })
  })
})

describe('while nothing is decided', () => {
  test('says how far the recording is', () => {
    const first = { pairs: 30, of: 60 }
    expect(adviceOf([whole({ first })])).toEqual({ early: first })
  })

  test('says nothing at all without a test', () => {
    expect(adviceOf([])).toEqual({})
  })
})
