import { describe, expect, test } from 'bun:test'
import { people } from './data.server.ts'
import { TESTED } from './result-words.ts'
import { resultOf, testedSkills } from './result.server.ts'
import { SIDES } from './result.ts'
import { caseOfSkill } from './tested.server.ts'
import { textOf } from './texts.server.ts'
import { countOver } from '../before-after-pages.ts'

const names = Object.keys(testedSkills())
const texts = names.flatMap((name) =>
  (resultOf(name)?.jobs ?? []).flatMap((job) => SIDES.flatMap((side) => textOf(name, job.id, side) ?? [])),
)

describe.skipIf(names.length === 0)('the skills with a published test', () => {
  test('each one stands on the plan and every job of a worded skill has a name', () => {
    const planned = new Set(people().flatMap(({ skills }) => skills.map(({ name }) => name)))
    expect(names.filter((name) => !planned.has(name))).toEqual([])
    const nameless = names.flatMap((name) =>
      (resultOf(name)?.jobs ?? []).filter(({ id }) => TESTED[name] && !TESTED[name].names[id]),
    )
    expect(nameless.map(({ id }) => id)).toEqual([])
  })

  test('every side of every job has its text', () => {
    const jobs = names.flatMap((name) => resultOf(name)?.jobs ?? [])
    expect(texts.length).toBe(jobs.length * SIDES.length)
    expect(texts.filter(({ pages, asked }) => pages.length === 0 || !asked)).toEqual([])
  })

  test('the marks in a text are as many as the judge counted, before and after', () => {
    const wrong = texts
      .filter(({ counts, facts }) => counts['removed'] && facts)
      .flatMap(({ job, side, pages, counts }) => {
        const totals = pages.map(countOver)
        const [before, after] = [0, 1].map((half) => totals.reduce((sum, pair) => sum + (pair[half] ?? 0), 0))
        const { right = 0, of = 0 } = counts['removed'] ?? {}
        return before === of && after === of - right
          ? []
          : [`${job} ${side}: ${before} ${after}, ${of} ${right}`]
      })
    expect(wrong).toEqual([])
  })

  test('the list of facts is as long as the number that the judge looked for', () => {
    const wrong = texts.filter(
      ({ facts, counts, notes }) => facts && facts.length !== (counts['kept']?.of ?? 0) - notes.added.length,
    )
    expect(wrong.map(({ job, side }) => `${job} ${side}`)).toEqual([])
  })

  test('a review that misses a defect is no mistake of the skill, because the measure that decides counts it', () => {
    const reviews = names.flatMap((name) => resultOf(name) ?? [])
    const missed = reviews.filter(({ measures }) =>
      measures.some(({ metric }) => metric === 'planted defects found in percent'),
    )
    expect(missed.flatMap(({ failures }) => failures)).toEqual([])
  })

  test('without the time of the whole job a test shows the time waiting for the model', () => {
    const clocks = names.flatMap((name) => {
      const entry = caseOfSkill(name)
      const timed = entry?.metrics.some((metric) => metric.name === 'total time in ms')
      const shown = resultOf(name)?.measures.find(({ kind }) => kind === 'time')?.metric
      return entry && !timed ? [shown] : []
    })
    expect(clocks.filter((metric) => metric !== 'time waiting for the model in ms')).toEqual([])
  })
})
