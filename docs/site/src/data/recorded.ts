import { suiteById } from '../suites.ts'
import { evalList } from './evals.server.ts'
import { firstPartOf } from './first-part.ts'
import type { Case, Item } from './model.ts'
import { caseOf } from './store.server.ts'
import { didByModel } from './whole-jobs.ts'

/** Where the tests with Claude stand, for the sentences that say what has run and what is missing. */
export type Recorded = {
  tests: number
  /** How many of the tests are a first part, whose numbers can still move. */
  parts: number
  sessions: number
  tools: string[]
  /** Tools on the list that no test with Claude has a result for. */
  missing: number
}

/** The sessions behind some jobs: for each job and side, the ones with a price, else as many as its most judged check counts. */
export const sessionsOf = (items: Pick<Item, 'outcomes' | 'ran'>[]): number =>
  items
    .flatMap(({ outcomes, ran }) => {
      if (ran) return Object.values(ran)
      const sides = new Map<string, number>()
      for (const check of Object.values(outcomes))
        for (const [arm, pass] of Object.entries(check))
          sides.set(arm, Math.max(sides.get(arm) ?? 0, pass.total))
      return [...sides.values()]
    })
    .reduce((sum, total) => sum + total, 0)

/** The jobs of the tests, with the sides of a test that is split by tool put back together. */
function jobsOf(parts: Case[]): Pick<Item, 'outcomes' | 'ran'>[] {
  const jobs = new Map<string, Pick<Item, 'outcomes' | 'ran'>>()
  for (const entry of parts)
    for (const item of entry.items) {
      const key = `${entry.id}/${item.id}`
      const { outcomes: checks, ran } = jobs.get(key) ?? { outcomes: {} }
      for (const [check, sides] of Object.entries(item.outcomes))
        checks[check] = Object.assign({}, checks[check], sides)
      jobs.set(key, { outcomes: checks, ran: item.ran || ran ? Object.assign({}, ran, item.ran) : undefined })
    }
  return [...jobs.values()]
}

/** Every published test that Claude did, each once however many tools it compares. */
export function recordedOf(listed: string[]): Recorded {
  const done = evalList().flatMap((meta) => {
    const suite = suiteById(meta.suite)
    const entry = suite && caseOf(suite, meta.id, meta.tool)
    return entry && didByModel(entry) ? [{ tool: meta.tool, entry }] : []
  })
  const cases = [...new Map(done.map(({ entry }) => [entry.id, entry])).values()]
  const tools = [...new Set(done.map(({ tool }) => tool))]
  return {
    tests: cases.length,
    parts: cases.filter(({ harness, declared }) => firstPartOf(harness.provisional ?? declared?.provisional))
      .length,
    sessions: sessionsOf(jobsOf(done.map(({ entry }) => entry))),
    tools,
    missing: listed.filter((tool) => !tools.includes(tool)).length,
  }
}
