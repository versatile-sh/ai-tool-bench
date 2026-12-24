import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import type { Item } from './model.ts'
import { METRICS, type Measured } from './scorecard.ts'
import { isRecord, stampedJson } from './stamped.server.ts'

/** The rounds of one job, one run on every side each: how many lost a time, and the bound on reasoning. */
export type JobRounds = { of: number; lost: number; lostTools: number; atMost: Record<string, number> }

type Counted = { runs: Set<number>; lost: Set<number>; tools: Set<number>; most: Map<string, number[]> }

const flagged = (row: Record<string, unknown>, ...names: string[]): boolean =>
  names.some((name) => row[name] === true)

const mean = (values: number[]): number => values.reduce((sum, value) => sum + value, 0) / values.length

/** The rows of a measures file, job by job. An older file has one mark for both kinds of time. */
export function roundsIn(rows: unknown[]): Map<string, JobRounds> {
  const jobs = new Map<string, Counted>()
  for (const row of rows) {
    if (!isRecord(row)) continue
    const { task, arm, run } = row
    if (typeof task !== 'string' || typeof arm !== 'string' || typeof run !== 'number') continue
    const job = jobs.get(task) ?? { runs: new Set(), lost: new Set(), tools: new Set(), most: new Map() }
    jobs.set(task, job)
    job.runs.add(run)
    if (flagged(row, 'model_times_left_out', 'times_left_out', 'computer_was_busy')) job.lost.add(run)
    if (flagged(row, 'tool_times_left_out', 'times_left_out', 'computer_was_busy')) job.tools.add(run)
    const most = row['thinking_at_most_ms']
    if (typeof most === 'number') job.most.set(arm, (job.most.get(arm) ?? []).concat(most))
  }
  return new Map(
    [...jobs].map(([task, { runs, lost, tools, most }]) => {
      const atMost = Object.fromEntries([...most].map(([arm, values]) => [arm, mean(values)]))
      return [task, { of: runs.size, lost: lost.size, lostTools: tools.size, atMost }]
    }),
  )
}

const measures = stampedJson((file) => roundsIn(Array.isArray(file) ? file : []))

export const roundsOf = (test: string): Map<string, JobRounds> | undefined =>
  /^[\w-]+$/.test(test) ? measures(join(dataRoot(), 'cases', test, 'measures.json')) : undefined

/** What the rounds of a recording add to a score of two sides. */
export function toldOfRounds(
  rounds: Map<string, JobRounds>,
  items: Pick<Item, 'id' | 'metrics'>[],
  arms: [string, string],
): Pick<Measured, 'atMost' | 'busy' | 'besideWork'> {
  const worked = items.filter((item) =>
    arms.every((arm) => item.metrics[METRICS.working]?.[arm] !== undefined),
  )
  const counts = [...rounds.values()]
  const total = (of: (job: JobRounds) => number): number => counts.reduce((sum, job) => sum + of(job), 0)
  const lost = total((job) => job.lost)
  const besideWork = total((job) => job.lostTools) - lost
  return {
    atMost: (side) => {
      const bounds = worked.flatMap((item) => rounds.get(item.id)?.atMost[arms[side]] ?? [])
      return bounds.length > 0 ? mean(bounds) : undefined
    },
    busy: lost > 0,
    ...(besideWork > 0 && { besideWork: { lost: besideWork, of: total((job) => job.of) } }),
  }
}
