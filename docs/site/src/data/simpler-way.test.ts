import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { briefScoreOf } from '../../app/components/score/data.server.ts'
import { sentence, shortOf } from '../../app/components/score/words.ts'
import { invented, type InventedSide } from '../machine/invented.ts'
import { trial } from '../machine/trial.ts'
import { suites } from '../suites.ts'
import { candidatesOf, judged } from './answers.server.ts'
import { toneOf } from './tone.ts'

const HELD = new Set(['held', 'better'])

/** The sides of a test that are proven to do better than the tool and keep the quality against nothing at all. */
const named = suites.flatMap(candidatesOf).flatMap((candidate) => {
  const { entry, side, reference, group } = candidate
  const { versus, state } = judged(candidate).facts
  if (!versus || state !== 'costs-more') return []
  const better = entry.comparisons.filter((one) => one.arm === side.arm && one.state === 'costs-more')
  const held = better.filter(({ against }) => {
    const alone = entry.comparisons.find((one) => one.arm === against && one.against === reference?.arm)
    return HELD.has(alone?.outcomes[0]?.verdict ?? '')
  })
  return [{ name: `${group.tool}/${group.id}`, held: held.length > 0 }]
})

test('a published test names a simpler way as the better one only when that way holds its quality', () => {
  expect(named.filter(({ held }) => !held)).toEqual([])
})

const withWay = (way: Partial<InventedSide>) =>
  trial(
    invented({
      id: 'toon-json',
      wanted: [10, 10],
      sides: [
        { name: 'raw', role: 'baseline', values: [1000, 1000] },
        { name: 'toon', role: 'candidate', values: [800, 800] },
        { name: 'jq-compact', role: 'control', values: [600, 600], ...way },
      ],
    }),
  )

const answered = () => {
  const answer = briefScoreOf('toon-json', 'toon')?.answer
  return answer && { ...answer, said: sentence(shortOf('en', answer, 'values')) }
}

describe('a simpler way that is shorter than the tool', () => {
  describe('and loses nothing', () => {
    const { begin, end } = withWay({})
    beforeAll(begin)
    afterAll(end)

    test('is named as the better one, and the tool has a catch', () => {
      expect(toneOf(answered())).toEqual({ tone: 'good', catch: true })
      expect(answered()).toMatchObject({ simpler: { more: true } })
      expect(answered()?.said).toContain('shortens more')
    })
  })

  describe('and loses something', () => {
    const { begin, end } = withWay({ kept: [4, 4] })
    beforeAll(begin)
    afterAll(end)

    test('is left out, and the tool is judged by what it does against nothing', () => {
      expect(toneOf(answered())).toEqual({ tone: 'good', catch: false })
      expect(answered()?.simpler).toBeUndefined()
      expect(answered()?.said).toBe('20% less to read, nothing lost.')
    })

    test('does not leave its verdict on the tool', () => {
      const candidate = suites.flatMap(candidatesOf).find(({ group }) => group.id === 'toon-json')
      const { state, versus } = judged(candidate!).facts
      expect([state, versus]).toEqual(['saves-quality-held', undefined])
    })
  })
})
