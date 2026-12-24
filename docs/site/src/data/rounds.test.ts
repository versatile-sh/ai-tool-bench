import { describe, expect, test } from 'bun:test'
import { roundsIn, toldOfRounds } from './rounds.server.ts'
import { METRICS } from './scorecard.ts'

const row = (run: number, arm: string, more: Record<string, unknown>) => ({ task: 'job', arm, run, ...more })

const item = { id: 'job', metrics: { [METRICS.working]: { plain: 9000, tool: 8000 } } }

describe('the rounds of a recording', () => {
  describe('with the two marks of a newer file', () => {
    const rounds = roundsIn([
      row(1, 'plain', { model_times_left_out: true, tool_times_left_out: true, thinking_at_most_ms: null }),
      row(2, 'plain', { model_times_left_out: false, tool_times_left_out: true, thinking_at_most_ms: 4000 }),
      row(3, 'plain', { model_times_left_out: false, tool_times_left_out: false, thinking_at_most_ms: 2000 }),
      row(2, 'tool', { model_times_left_out: false, tool_times_left_out: true, thinking_at_most_ms: 1000 }),
    ])

    test('counts a round once, however many sides it has', () => {
      expect(rounds.get('job')).toEqual({
        of: 3,
        lost: 1,
        lostTools: 2,
        atMost: { plain: 3000, tool: 1000 },
      })
    })

    test('bounds the reasoning of each side and says what ran beside other work', () => {
      const told = toldOfRounds(rounds, [item], ['plain', 'tool'])

      expect([told.atMost!(0), told.atMost!(1), told.busy]).toEqual([3000, 1000, true])
      expect(told.besideWork).toEqual({ lost: 1, of: 3 })
    })
  })

  describe('with the one mark of an older file', () => {
    const rounds = roundsIn([row(1, 'plain', { times_left_out: true }), row(2, 'plain', {})])

    test('loses every time of the round and has no bound', () => {
      const told = toldOfRounds(rounds, [item], ['plain', 'tool'])

      expect(rounds.get('job')).toMatchObject({ of: 2, lost: 1, lostTools: 1 })
      expect([told.atMost!(0), told.busy, told.besideWork]).toEqual([undefined, true, undefined])
    })
  })
})
