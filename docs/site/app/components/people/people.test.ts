import { describe, expect, test } from 'bun:test'
import { CHECKS } from './checks.ts'
import { people } from './data.server.ts'
import { planPt } from './plan.pt.ts'
import { NO_FAIR_TEST } from './untested.ts'
import { told } from './words.ts'

const NUMBERS: Record<number, string> = {
  1: 'one',
  2: 'two',
  4: 'four',
  5: 'five',
  6: 'six',
  8: 'eight',
  10: 'ten',
}

const skills = people().flatMap((person) => person.skills)

describe.skipIf(skills.length === 0)('the words and pictures of the skills on the plan', () => {
  test('every skill has its own words in both languages', () => {
    expect(skills.filter(({ id }) => told('pt-br', id, '', '').does === '')).toEqual([])
    expect(skills.filter(({ id }) => told('en', id, '', '').does === '')).toEqual([])
  })

  test('every sentence that the page shows from the plan has its Portuguese', () => {
    const sentences = skills.flatMap(({ job, judge, second, unjudged = '' }) => [
      job,
      judge,
      second,
      unjudged,
    ])
    expect(sentences.filter((sentence) => sentence !== '' && !planPt[sentence])).toEqual([])
  })

  test('a skill without a fair test says why and draws no test', () => {
    const ids = new Set(skills.map(({ id }) => id))
    expect(Object.keys(NO_FAIR_TEST).filter((id) => !ids.has(id))).toEqual([])
    expect(Object.keys(NO_FAIR_TEST).filter((id) => CHECKS[id])).toEqual([])
  })

  test('every picture draws as many things as the plan names', () => {
    const planned = skills.filter(({ id }) => !NO_FAIR_TEST[id])
    const wrong = planned.flatMap(({ id, job, judge }) => {
      const plan = `${job} ${judge}`.toLowerCase()
      const steps = CHECKS[id]?.steps ?? []
      const missing = steps.filter(({ sign, count, texts }) =>
        texts
          ? texts.some((text) => !plan.includes(text))
          : Array.isArray(sign)
            ? sign.some((state) => !plan.includes(state))
            : count !== undefined && !plan.includes(NUMBERS[count] ?? String(count)),
      )
      return steps.length === 0 || missing.length > 0 ? [id] : []
    })
    expect(wrong).toEqual([])
  })
})
