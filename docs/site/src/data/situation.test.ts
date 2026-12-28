import { describe, expect, test } from 'bun:test'
import type { Answer } from './scorecard.ts'
import { LEAN, leanOf, situationOf } from './situation.ts'

const open: Answer = { main: 'price', change: -4, proven: false, failed: false, lost: false }

const of = (more: Partial<Answer>): Answer => ({ ...open, ...more })

describe('what stands behind a result', () => {
  test('tested, and the range lies on both sides of zero: no clear difference', () => {
    expect(situationOf(of({ typical: -2, interval: [-4.6, 2.3] }))).toBe('no clear difference')
  })

  test('tested, without a range: nothing is guessed', () => {
    expect(situationOf(open)).toBe('no clear difference')
  })

  test('tested, and nearly the whole range lies on one side: it leans', () => {
    expect(situationOf(of({ typical: -4, interval: [-7.5, -0.6] }))).toBe('probably saves')
    expect(situationOf(of({ change: 2.6, typical: 3, interval: [0.9, 5.8] }))).toBe('probably costs more')
  })

  test('a proven saving whose work is not shown to stay as good says so', () => {
    expect(situationOf(of({ change: -20, proven: true, doubt: true }))).toBe('saves, work open')
  })

  test('too few examples come before every other word', () => {
    expect(situationOf(of({ change: 0.2, few: true }))).toBe('too few')
    expect(situationOf(of({ change: 35, few: true, typical: 30 }))).toBe('too few')
  })

  test('a shorter text whose tool never did a whole job is no yes', () => {
    const shorter = of({ main: 'read', change: -30, proven: true })
    expect(situationOf(shorter)).toBe('saves')
    expect(situationOf({ ...shorter, textOnly: true })).toBe('shorter, whole job open')
    expect(situationOf({ ...shorter, textOnly: true, lost: true })).toBe('saves, loses')
  })

  test('the settled results keep their own words', () => {
    expect(situationOf(of({ change: -20, proven: true }))).toBe('saves')
    expect(situationOf(of({ change: 20, proven: true }))).toBe('costs more')
    expect(situationOf(of({ change: 1, spoiled: true }))).toBe('work got worse')
    expect(situationOf(of({ change: -0.4 }))).toBe('almost no change')
    expect(situationOf(of({ early: { pairs: 20, of: 60 } }))).toBe('first part')
  })
})

describe('the rule for a result that leans to one side', () => {
  const leaning = of({ typical: -4, interval: [-9, 1] })

  test('at most a tenth of the length of the range lies on the other side', () => {
    expect(LEAN).toBe(0.1)
    expect(leanOf(leaning)).toBe('less')
    expect(leanOf({ ...leaning, interval: [-9, 1.1] })).toBeUndefined()
    expect(leanOf(of({ change: 4, typical: 4, interval: [-1, 9] }))).toBe('more')
    expect(leanOf(of({ change: 4, typical: 4, interval: [-1.1, 9] }))).toBeUndefined()
  })

  test('the change of all jobs and the one of a typical job point the same way', () => {
    expect(leanOf({ ...leaning, change: 4 })).toBeUndefined()
    expect(leanOf({ ...leaning, typical: 1 })).toBeUndefined()
  })

  test('most jobs that moved do not go the other way', () => {
    expect(leanOf({ ...leaning, mostOnly: { way: 'worse', unchanged: 0 } })).toBeUndefined()
    expect(leanOf({ ...leaning, mostOnly: { way: 'better', unchanged: 0 } })).toBe('less')
  })

  test('a change under one per cent, a first part, a proven or a spoiled result never leans', () => {
    expect(leanOf({ ...leaning, change: -0.9 })).toBeUndefined()
    expect(leanOf({ ...leaning, early: { pairs: 20, of: 60 } })).toBeUndefined()
    expect(leanOf({ ...leaning, proven: true })).toBeUndefined()
    expect(leanOf({ ...leaning, spoiled: true })).toBeUndefined()
  })

  test('a saving leans only while the work is shown to stay as good; a cost needs no such proof', () => {
    expect(leanOf({ ...leaning, doubt: true })).toBeUndefined()
    expect(leanOf(of({ change: 4, typical: 4, interval: [1, 9], doubt: true }))).toBe('more')
  })
})
