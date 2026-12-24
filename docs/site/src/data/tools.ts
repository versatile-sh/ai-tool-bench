import type { Suite } from '../suites.ts'
import type { Case, MetricSpec } from './model.ts'

export type Tool = { id: string; cases: Case[] }

/** The tool a case is about: as declared, or the known tool its id names after the kind of session. */
export function toolOfCase(suite: Suite, id: string, declared?: string): string {
  const name = id.replace(/^(work|agent-rewrite)-/, '')
  const named = Object.keys(suite.tools).find((tool) => name === tool || name.startsWith(`${tool}-`))
  return declared ?? suite.toolOfCase[id] ?? named ?? id.split('-')[0] ?? id
}

export function toolsOf(suite: Suite, cases: Case[]): Tool[] {
  const byTool = new Map<string, Case[]>()
  for (const entry of cases) {
    if (suite.instrument.includes(entry.id)) continue
    byTool.set(entry.tool, [...(byTool.get(entry.tool) ?? []), entry])
  }
  return [...byTool].map(([id, list]) => ({ id, cases: list })).toSorted((a, b) => a.id.localeCompare(b.id))
}

export const instrumentCases = (suite: Suite, cases: Case[]): Case[] =>
  cases.filter((entry) => suite.instrument.includes(entry.id))

export const mainMetric = (entry: Case): MetricSpec | undefined => entry.metrics.find((m) => !m.yesNo)

export function sourceOf(tool: Tool): string | undefined {
  const url = tool.cases.flatMap((c) => c.inputs).find((i) => i.name === tool.id)?.url
  return url?.match(/^https:\/\/github\.com\/[^/]+\/[^/]+/)?.[0] ?? url
}
