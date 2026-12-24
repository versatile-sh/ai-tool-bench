import { list, num, obj, text } from './parse.ts'

/** The file in which the benchmark says how much a whole job can save at most. */
export const CEILINGS = 'docs/whole-jobs.json'

/** The most that all shorter ways without a loss can take off the price of a job, counted in one recording. */
export type Ceiling = {
  test: string
  /** True for jobs that were made for no command in particular. */
  usual: boolean
  /** What the jobs are, in the English words of the benchmark. */
  jobs: string
  sessions: number
  /** What everything that the AI reads makes of the price, in per cent. */
  read: number
  /** What can be saved of the price, in per cent. */
  most: number
  /** The commands without a shorter way and their share of the price, the largest first. */
  without: { command: string; share: number }[]
  /** Where the whole price goes, in per cent; absent in a file that does not count it. */
  parts?: { read: number; written: number; beginning: number; reasoning: number }
}

function partsOf(value: unknown): Ceiling['parts'] {
  const raw = obj(value)
  const [read, written, beginning, reasoning] = ['read', 'written', 'beginning', 'reasoning'].map((name) =>
    num(raw[`${name}_pct`]),
  )
  if (read === undefined || written === undefined || beginning === undefined || reasoning === undefined)
    return undefined
  return { read, written, beginning, reasoning }
}

function commandOf(value: unknown): Ceiling['without'] {
  const raw = obj(value)
  const [command, share] = [text(raw['command']), num(raw['pct'])]
  return command && share !== undefined ? [{ command, share }] : []
}

/** Every recording of the file in its order; one without its numbers is left out. */
export function readCeilings(value: unknown): Ceiling[] {
  return list(value).flatMap((entry) => {
    const raw = obj(entry)
    const [test, jobs = ''] = [text(raw['test']), text(raw['jobs'])]
    const [sessions, read, most] = ['sessions', 'read_pct', 'most_pct'].map((name) => num(raw[name]))
    if (!test || !sessions || read === undefined || most === undefined) return []
    const without = list(raw['without_a_way']).flatMap(commandOf)
    const parts = partsOf(raw['parts'])
    return [
      { test, usual: raw['usual'] === true, jobs, sessions, read, most, without, ...(parts && { parts }) },
    ]
  })
}
