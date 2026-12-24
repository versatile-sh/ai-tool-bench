import type { Awaited, Suite } from '../suites.ts'
import type { Case } from './model.ts'
import { suiteData } from './store.server.ts'
import { didByModel } from './whole-jobs.ts'

const takesPart = (entry: Case, tool: string): boolean =>
  entry.tool === tool || entry.arms.some((arm) => arm.role === 'candidate' && arm.name === tool)

/** What a tool still waits for: nothing once a case of ours with whole jobs has a result that it takes part in. */
export function awaitedOf(
  suite: Suite,
  tool: string,
  cases: Case[] = suiteData(suite).cases,
): Awaited | undefined {
  const measured = cases.some((entry) => didByModel(entry) && takesPart(entry, tool))
  return measured ? undefined : suite.awaited[tool]
}
