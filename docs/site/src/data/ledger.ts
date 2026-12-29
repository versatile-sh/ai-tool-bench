import type { LanguageId } from '../languages.ts'
import type { QualityVerdict, Role, Silence, Source, SourceKind, State, Verdict, ToolRuns } from './model.ts'

export const METRIC_COLUMNS = ['cost', 'tokens', 'lines', 'steps', 'time'] as const

export type MetricColumn = (typeof METRIC_COLUMNS)[number]

/** One value of a side; `verdict` is what the data say about it against the reference. */
export type Measure = {
  metric: string
  value: number
  change?: number
  interval?: [number, number]
  verdict?: Verdict
  /** The plain words of a proven verdict, such as cheaper job. */
  says?: string
  /** Items that did not move, which no verdict speaks about. */
  equal?: number
  /** Set where most items went one way and the average may not have moved. */
  mostOnly?: 'better' | 'worse'
  visible?: number
}

/** How often the job was done; without counts when the source published only a total. */
export type PassRate = {
  pct: number
  passed?: number
  total?: number
  interval?: [number, number]
  totalOnly?: boolean
  verdict?: QualityVerdict
  general?: boolean
  /** The test counted it and gives it no verdict. */
  unasked?: boolean
}

/** A second check of the same jobs, such as bad input handled beside the normal tests. */
export type Second = Omit<PassRate, 'verdict'> & {
  name: string
  worse: boolean
  verdict?: QualityVerdict | Silence
}

/** One line of the table: one side on one set of jobs. */
export type Line = {
  part?: 'checked' | 'unchecked'
  state?: State
  losesFacts: boolean
  quality?: PassRate
  qualityName?: string
  second?: Second
  measures: Partial<Record<MetricColumn, Measure>>
  items: number
}

export type LedgerSide = {
  key: string
  arm: string
  label: Record<LanguageId, string>
  role: Role
  lines: Line[]
  /** How often each job ran on this side: the fewest and the most. */
  runs?: [from: number, to: number]
  toolRuns?: ToolRuns
  pasted?: boolean
  model?: string
  source: Source
  measuredBy?: string
  date?: string
  proof: string
}

export const SECTIONS = ['jobs', 'pieces'] as const

/** Whole jobs judged by tests come first; tests of one isolated piece follow. */
export type Section = (typeof SECTIONS)[number]

export type Group = {
  section: Section
  source: Source
  detail?: string
  suite: string
  tool: string
  id: string
  name: string
  idea?: string
  quality?: string
  unit: Record<LanguageId, string>
  deciding: MetricColumn
  sides: LedgerSide[]
}

export type Filter = { tool?: string; by?: SourceKind; view: 'table' | 'chart' }

export type Ledger = {
  groups: Group[]
  tools: string[]
  sources: SourceKind[]
  filter: Filter
}
