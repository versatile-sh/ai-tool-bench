import { describe, expect, test } from 'bun:test'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { briefScoreOf } from '../../app/components/score/data.server.ts'
import { dataRoot } from '../root.ts'
import { evalList } from './evals.server.ts'
import { report } from './report.server.ts'
import { testedOf } from './tested.ts'

type Session = { task: string; arm: string }

const item = (id: string, ran?: Record<string, number>) => ({ id, ran, outcomes: {}, metrics: {} })

describe('how much was tested', () => {
  test('counts the jobs and the sessions of the two sides that are compared, and no other side', () => {
    const items = [item('a', { none: 3, own: 2, other: 9 }), item('b', { none: 3, own: 3, other: 9 })]
    expect(testedOf(items, ['none', 'own'], { model: true })).toEqual({ examples: 2, sessions: 11 })
  })

  test('leaves out a job that only one of the two sides did', () => {
    const items = [item('a', { none: 3, own: 2 }), item('b', { none: 3 }), item('c', { other: 3 })]
    expect(testedOf(items, ['none', 'own'], { model: true })).toEqual({ examples: 1, sessions: 5 })
  })

  test('a comparison of texts has no session', () => {
    const texts: Parameters<typeof testedOf>[0] = [
      { ...item('a'), metrics: { tokens: { raw: 10, own: 5 } } },
      { ...item('b'), metrics: { tokens: { raw: 10 } } },
    ]
    expect(testedOf(texts, ['raw', 'own'], { model: false, metric: 'tokens' })).toEqual({
      examples: 1,
      sessions: 0,
    })
  })
})

const recordedIn = (id: string): Session[] => {
  const file = join(dataRoot(), 'cases', id, 'recording.json')
  if (!existsSync(file)) return []
  const recording: { sessions: Session[] } = JSON.parse(readFileSync(file, 'utf8'))
  return recording.sessions
}

describe('the counts of the published results', () => {
  const whole = evalList().filter(
    ({ model, section }) => model && model !== 'none' && section !== 'instrument',
  )

  test('there are results with whole jobs to check', () => {
    expect(whole.length).toBeGreaterThan(10)
  })

  test('are the jobs of the recording, and never more sessions than it holds for the two sides', () => {
    for (const meta of whole) {
      const tested = briefScoreOf(meta.id, meta.tool)?.tested
      const { base, main } = report(meta)
      const own = recordedIn(meta.id).filter(({ arm }) => arm === base.arm || arm === main.arm)
      const jobs = new Set(own.map(({ task }) => task))
      expect([meta.id, tested?.examples]).toEqual([meta.id, jobs.size])
      expect(tested?.sessions).toBeGreaterThan(0)
      expect(tested?.sessions).toBeLessThanOrEqual(own.length)
    }
  })
})
