import { suiteById } from '../suites.ts'
import { suiteData } from './store.server.ts'
import { instrumentCases, sourceOf, toolsOf, type Tool } from './tools.ts'
import { caseView, type CaseView, type Row } from './view.ts'

export type ToolView = {
  suite: string
  id: string
  instrument: boolean
  source?: string
  evidence: Row['evidence'][]
  cases: CaseView[]
}

export function findTool(suiteId: string | undefined, toolId: string | undefined): Tool | undefined {
  const suite = suiteById(suiteId)
  if (!suite) return undefined
  const { cases } = suiteData(suite)
  const instruments = instrumentCases(suite, cases).map((entry) => ({ id: entry.tool, cases: [entry] }))
  return [...toolsOf(suite, cases), ...instruments].find((tool) => tool.id === toolId)
}

export function toolView(suiteId: string | undefined, toolId: string | undefined): ToolView | undefined {
  const suite = suiteById(suiteId)
  const tool = findTool(suiteId, toolId)
  if (!suite || !tool) return undefined
  return {
    suite: suite.id,
    id: tool.id,
    instrument: tool.cases.every((entry) => suite.instrument.includes(entry.id)),
    source: sourceOf(tool),
    evidence: [...new Set(tool.cases.map((entry) => entry.evidence))],
    cases: tool.cases.map((entry) => caseView(entry, suite.id)),
  }
}
