import { describe, expect, test } from 'bun:test'
import { parseCase } from './parse.ts'

/** What the engine writes for a measure: zeros everywhere when no example has it. */
const written = (n: number, mean: number) => ({
  n,
  total: n * mean,
  mean,
  median: mean,
  min: mean,
  max: mean,
})

describe('the numbers of one side', () => {
  const read = parseCase(
    {
      id: 'whole-jobs',
      standings: [
        {
          arm: 'tool',
          scores: {
            'facts kept in what the agent read in percent': written(0, 0),
            'tool calls': written(13, 0),
          },
        },
      ],
    },
    () => 'tool',
  )
  const scores = read?.standings[0]?.scores ?? {}

  test('leave out a measure that no example has, which is written as zero', () => {
    expect(scores).not.toHaveProperty('facts kept in what the agent read in percent')
  })

  test('keep a zero that was counted', () => {
    expect(scores).toMatchObject({ 'tool calls': { n: 13, mean: 0 } })
  })
})
