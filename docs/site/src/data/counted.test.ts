import { describe, expect, test } from 'bun:test'
import { droppedWords, unchangedWords, unnumberedWords, untimedWords } from './counted.ts'

describe('a sentence about a count', () => {
  test('speaks of one job as one', () => {
    expect([unchangedWords('pt-br', 1), unchangedWords('en', 1)]).toEqual(['1 não mudou', '1 did not change'])
    expect([unnumberedWords('pt-br', 1), unnumberedWords('en', 1)]).toEqual([
      '1 não tem números publicados.',
      '1 has no published numbers.',
    ])
    expect([droppedWords('pt-br', 1), droppedWords('en', 1)]).toEqual([
      '1 tarefa sem esses números ficou de fora.',
      '1 job without these numbers is left out.',
    ])
  })

  test('says whether a job has no time at all or only from some runs', () => {
    expect(untimedWords('pt-br', { lost: 5, of: 5 })).toBe(
      'Tempo não medido: o computador estava ocupado nas 5 vezes.',
    )
    expect(untimedWords('en', { lost: 3, of: 5 })).toBe(
      'Time from 2 of 5 runs: the computer was busy in the others.',
    )
  })

  test('speaks of two as many', () => {
    expect([unchangedWords('pt-br', 2), unchangedWords('en', 2)]).toEqual([
      '2 não mudaram',
      '2 did not change',
    ])
    expect(unnumberedWords('en', 2)).toBe('2 have no published numbers.')
    expect(droppedWords('pt-br', 2)).toBe('2 tarefas sem esses números ficaram de fora.')
  })
})
