import { describe, expect, test } from 'bun:test'
import { openedIn, searchOf } from './address.ts'

const read = (search: string, example?: string) => openedIn(new URLSearchParams(search), example)

describe('the text that an address shows', () => {
  test('is the example of the plan as long as the address names no text', () => {
    expect(read('', 'tower-clock')).toEqual({ job: 'tower-clock', side: 'skill' })
    expect(read('').job).toBeUndefined()
  })

  test('is the same after it was written and read again', () => {
    const opened = { job: 'power-cut', side: 'alone' as const, way: '3' }
    expect(searchOf(opened)).toBe('?text=power-cut&side=alone&way=3-power-cut')
    expect(read(searchOf(opened), 'tower-clock')).toEqual(opened)
  })

  test('is still there for older links, which could name several texts or none', () => {
    const older = 'text=rye-bread&text=power-cut&way=2-power-cut&way=3-rye-bread'
    expect(read(older)).toMatchObject({ job: 'rye-bread', way: '3' })
    expect(read('text=none', 'tower-clock').job).toBe('tower-clock')
  })

  test('has no wording of another text and no side that does not exist', () => {
    expect(read('text=rye-bread&side=nobody&way=3-power-cut')).toEqual({ job: 'rye-bread', side: 'skill' })
  })

  test('passes the filter of the server, which keeps names of up to 40 signs', () => {
    const search = searchOf({ job: 'rye-bread', side: 'sentence', way: '12' })
    for (const value of new URLSearchParams(search).values()) expect(value).toMatch(/^[\w-]{1,40}$/)
  })
})
