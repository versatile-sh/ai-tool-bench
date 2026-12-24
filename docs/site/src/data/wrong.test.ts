import { describe, expect, test } from 'bun:test'
import type { Pass } from './model.ts'
import { saidAlready, wrongOf, type Judged } from './wrong.ts'

const of = (passed: number): Pass => ({ passed, total: 5, pct: 20 * passed })

const job = (id: string, without: number, own: number): Judged => ({
  id,
  job: id,
  right: [of(without), of(own)],
})

const read = (id: string, own: number) => ({ id, metrics: { read: { plain: 100, tool: own } } })

const found = (jobs: Judged[], own = 60) => wrongOf(jobs, [read('multer', own)], 'read', ['plain', 'tool'])

describe('the job that went wrong', () => {
  describe('when the tool side passed less often', () => {
    test('is the one with the largest drop, and counts the others', () => {
      expect(found([job('qs', 5, 4), job('multer', 5, 3), job('koa', 4, 5)])).toMatchObject({
        job: 'multer',
        jobs: 2,
        unread: 2,
      })
    })

    test('takes of two equal drops the one that the list shows first, and says its kind', () => {
      const fix = { ...job('ws', 5, 3), asks: 'fix', change: -30 }
      const build = { ...job('yaml', 5, 3), asks: 'build', change: -4 }

      expect(found([fix, build])).toMatchObject({ job: 'yaml', asks: 'build', jobs: 2 })
    })

    test('says nothing about reading when the agent read what it needed', () => {
      expect(found([job('multer', 5, 3)], 100)?.unread).toBeUndefined()
    })
  })

  describe('when no job passed less often', () => {
    test('is none', () => {
      expect(found([job('qs', 5, 5), job('koa', 4, 5)])).toBeUndefined()
    })
  })
})

describe('the worst project beside the job that went wrong', () => {
  const worst = { name: 'multer', reference: of(5), candidate: of(3) }

  test('is not said twice when it is that one job, with the same counts', () => {
    expect(saidAlready({ job: 'multer', jobs: 1, without: of(5), own: of(3) }, worst)).toBe(true)
  })

  test('is not said twice when the job and its project have different names', () => {
    expect(saidAlready({ job: 'go-any', jobs: 1, without: of(5), own: of(3) }, worst)).toBe(true)
  })

  test('is said when other jobs did worse too', () => {
    expect(saidAlready({ job: 'multer', jobs: 2, without: of(5), own: of(3) }, worst)).toBe(false)
  })

  test('is said when the project counts differ from the job counts', () => {
    expect(saidAlready({ job: 'multer', jobs: 1, without: of(1), own: of(0) }, worst)).toBe(false)
  })
})
