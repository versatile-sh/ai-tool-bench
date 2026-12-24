import { describe, expect, test } from 'bun:test'
import { alone, openedIn, searchOf, toggled } from './address.ts'

const read = (search: string, example?: string) => openedIn(new URLSearchParams(search), example)

describe('the texts that an address opens', () => {
  test('opens the example of the plan as long as the address names no text', () => {
    expect(read('', 'tower-clock')).toEqual({ jobs: ['tower-clock'], side: 'skill', ways: {} })
    expect(read('').jobs).toEqual([])
  })

  test('says the same after it was written and read again', () => {
    const opened = { jobs: ['rye-bread', 'power-cut'], side: 'alone' as const, ways: { 'power-cut': '3' } }
    expect(searchOf(opened)).toBe('?text=rye-bread&text=power-cut&side=alone&way=3-power-cut')
    expect(read(searchOf(opened), 'tower-clock')).toEqual(opened)
  })

  test('closing the last text leaves none open, not the example', () => {
    const closed = searchOf(toggled(read('', 'tower-clock'), 'tower-clock'))
    expect(closed).toBe('?text=none')
    expect(read(closed, 'tower-clock').jobs).toEqual([])
  })

  test('forgets the wording of a text that is closed, and a side that does not exist', () => {
    expect(searchOf({ jobs: ['rye-bread'], side: 'skill', ways: { 'power-cut': '3' } })).toBe(
      '?text=rye-bread',
    )
    expect(read('side=nobody&way=rye-bread').side).toBe('skill')
  })

  test('a link names only its own text, whatever else is open', () => {
    const opened = { jobs: ['rye-bread', 'power-cut'], side: 'skill' as const, ways: { 'rye-bread': '2' } }
    expect(searchOf(alone(opened, 'power-cut'))).toBe('?text=power-cut')
    expect(searchOf(alone(toggled(opened, 'power-cut'), 'power-cut'))).toBe('?text=none')
  })

  test('every part passes the filter of the server, which keeps names of up to 40 signs', () => {
    const search = searchOf({ jobs: ['rye-bread'], side: 'sentence', ways: { 'rye-bread': '12' } })
    for (const value of new URLSearchParams(search).values()) expect(value).toMatch(/^[\w-]{1,40}$/)
  })
})
