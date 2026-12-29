import { list, num, obj, text } from './parse.ts'

/** Where the benchmark counted the prices of the smaller starts of Claude Code. */
export const START_PRICES = 'docs/whole-start.json'

/** The change of the price of all jobs together in per cent, with its 95% range. */
export type StartChange = { change: number; range: [low: number, high: number]; calculated?: true }

/** One smaller start beside the usual one, by how much of the start another session had stored before. */
export type StartPrices = {
  /** The test whose sessions were counted. */
  test: string
  side: string
  jobs: number
  projects: number
  alone: StartChange
  soon: StartChange
  stored: StartChange
}

function changeOf(value: unknown): StartChange | undefined {
  const { total_change_pct: total, ci95_pct: range, calculated } = obj(value)
  const [change, [low, high]] = [num(total), list(range).map(num)]
  if (change === undefined || low === undefined || high === undefined) return undefined
  return { change, range: [low, high], ...(calculated === true && { calculated }) }
}

/** The counted prices as the benchmark wrote them; a start without all three is left out. */
export const readStartPrices = (value: unknown): StartPrices[] =>
  list(value).flatMap((entry) => {
    const one = obj(entry)
    const [test, side] = [text(one['test']), text(one['side'])]
    const [jobs, projects] = [num(one['jobs']), num(one['projects'])]
    const [alone, soon, stored] = ['alone', 'right_after_another', 'start_in_the_cache'].map((key) =>
      changeOf(one[key]),
    )
    return test && side && jobs && projects && alone && soon && stored
      ? [{ test, side, jobs, projects, alone, soon, stored }]
      : []
  })
