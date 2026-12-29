import { describe, expect, test } from 'bun:test'
import { isSlight } from '../../../src/data/duel.ts'
import { evalList } from '../../../src/data/evals.server.ts'
import { isFilled } from '../../../src/data/scorecard.ts'
import { isStrict, toneOf } from '../../../src/data/tone.ts'
import { landingData } from '../landing/data.server.ts'
import { briefScoreOf } from './data.server.ts'

const published = () =>
  evalList().flatMap(({ id, tool }) => {
    const score = briefScoreOf(id, tool)
    return score?.answer ? [{ name: `${tool} in ${id}`, answer: score.answer, rows: score.card.rows }] : []
  })

describe('the colours of what is published', () => {
  const all = published()

  test('are green, yellow or red wherever there is a result, and only green has a catch', () => {
    for (const { name, answer } of all) {
      const { tone, catch: caught } = toneOf(answer)
      expect([name, ['good', 'even', 'bad'].includes(tone)]).toEqual([name, true])
      if (caught) expect([name, tone]).toEqual([name, 'good'])
    }
  })

  test('are never green where fewer answers are right and the check does not hold it', () => {
    const fewer = all.filter(({ rows }) => {
      const right = rows.filter(isFilled).find(({ id }) => id === 'right')
      return right?.mark === 'worse' && right.fewer
    })
    expect(fewer.filter(({ answer }) => toneOf(answer).tone === 'good')).toEqual([])
  })

  test('are yellow for a proven change of one per cent or more only where something is lost or a way of ours needs more', () => {
    const proven = all.filter(
      ({ answer }) => answer.proven && !isSlight(answer.change) && !answer.lost && !isStrict(answer),
    )
    expect(proven.filter(({ answer }) => toneOf(answer).tone === 'even').map(({ name }) => name)).toEqual([])
  })

  test('are the same on the first page, one for each tool', () => {
    const { tools } = landingData()
    expect(new Set(tools.map(({ tool }) => tool)).size).toBe(tools.length)
    for (const { tool, tone, catch: caught, answer } of tools) {
      const toned = toneOf(answer)
      expect([tool, tone, caught]).toEqual([tool, toned.tone, toned.catch])
    }
  })
})
