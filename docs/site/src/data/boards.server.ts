import { suiteById, suites, type Suite } from '../suites.ts'
import type { Case, Evidence, Harness, Pass, Quality, Role, State } from './model.ts'
import { timeOf } from './time.ts'
import { slugOf } from './parse.ts'
import { suiteData } from './store.server.ts'
import { hides } from './verdict.ts'

export type ColumnId = 'cost' | 'size' | 'time' | 'steps'

export const COLUMNS: ColumnId[] = ['cost', 'size', 'time', 'steps']

export type Cell = { mean: number; change?: number; interval?: [number, number] }

/** One side of an experiment as a row of the scoreboard. */
export type BoardRow = {
  arm: string
  role: Role
  state?: State
  losesFacts: boolean
  quality?: Pass
  qualityChange?: Quality
  cells: Partial<Record<ColumnId, Cell>>
}

export type BoardCase = {
  id: string
  tool: string
  title: string
  question?: string
  evidence: Evidence
  harness: Harness
  items: number
  columns: { id: ColumnId; metric: string }[]
  missing: ColumnId[]
  qualityName?: string
  rows: BoardRow[]
}

export type Board = { suite: string; id: string; name: string; cases: BoardCase[] }

const SIZE = [/^lines$/i, /^tokens$/i, /input tokens/i, /tokens/i, /bytes/i]

function columnMetric(id: ColumnId, entry: Case): string | undefined {
  const time = id === 'time' ? timeOf(entry)?.metric : undefined
  if (time) return time
  const measured = entry.metrics.filter((metric) => !metric.yesNo).map((metric) => metric.name)
  if (id === 'cost') return measured.find((name) => /cost/i.test(name))
  if (id === 'time') return measured.find((name) => /latency|duration|time/i.test(name))
  if (id === 'steps') return measured.find((name) => /turns|steps/i.test(name))
  for (const pattern of SIZE) {
    const found = measured.find((name) => pattern.test(name))
    if (found) return found
  }
  return undefined
}

const nameOfBoard = (entry: Case): string => entry.harness.board ?? entry.tool

const ORDER: Record<Role, number> = { baseline: 0, control: 1, candidate: 2 }

export function boardCase(entry: Case): BoardCase {
  const columns = COLUMNS.flatMap((id) => {
    const metric = columnMetric(id, entry)
    return metric ? [{ id, metric }] : []
  })
  const qualityName = entry.standings.flatMap((standing) => Object.keys(standing.quality))[0]
  const baseline = entry.arms.find((arm) => arm.role === 'baseline')?.name
  const rows = entry.standings
    .toSorted((a, b) => ORDER[a.role] - ORDER[b.role])
    .map((standing): BoardRow => {
      const comparison = entry.comparisons.find((c) => c.arm === standing.arm && c.against === baseline)
      const cells = Object.fromEntries(
        columns.flatMap(({ id, metric }) => {
          const score = standing.scores[metric]
          return score ? [[id, { mean: score.mean, change: score.change, interval: score.interval }]] : []
        }),
      )
      return {
        arm: standing.arm,
        role: standing.role,
        state: comparison?.state,
        losesFacts: hides(comparison?.facts),
        quality: qualityName ? standing.quality[qualityName] : undefined,
        qualityChange: comparison?.outcomes.find((outcome) => outcome.name === qualityName),
        cells,
      }
    })
  return {
    id: entry.id,
    tool: entry.tool,
    title: entry.title,
    question: entry.question,
    evidence: entry.evidence,
    harness: entry.harness,
    items: entry.items.length,
    columns,
    missing: COLUMNS.filter((id) => !columns.some((column) => column.id === id)),
    qualityName,
    rows,
  }
}

/** The cases a board may show: every one but the checks of the instrument itself. */
export const inBoards = (suite: Suite): Case[] =>
  suiteData(suite).cases.filter((entry) => !suite.instrument.includes(entry.id))

/** One board per kind of tool, in the order of its first case. Kinds are never mixed, so tools that do different jobs are never ranked together. */
export function boardsOf(suite: Suite): Board[] {
  const boards = new Map<string, Board>()
  for (const entry of inBoards(suite)) {
    const name = nameOfBoard(entry)
    const id = slugOf(name)
    const board = boards.get(id) ?? { suite: suite.id, id, name, cases: [] }
    board.cases.push(boardCase(entry))
    boards.set(id, board)
  }
  return [...boards.values()]
}

export const allBoards = (): Board[] => suites.flatMap(boardsOf)

export function findBoard(suiteId: string | undefined, boardId: string | undefined): Board | undefined {
  const suite = suiteById(suiteId)
  return suite ? boardsOf(suite).find((board) => board.id === boardId) : undefined
}

export function boardOfCase(suite: Suite, caseId: string): { id: string; name: string } | undefined {
  const entry = suiteData(suite).cases.find((candidate) => candidate.id === caseId)
  return entry ? { id: slugOf(nameOfBoard(entry)), name: nameOfBoard(entry) } : undefined
}

/** The case a board opens with: the first one that checks quality, else the first one. */
export const leadCase = (board: Board): BoardCase | undefined =>
  board.cases.find((entry) => entry.qualityName) ?? board.cases[0]
