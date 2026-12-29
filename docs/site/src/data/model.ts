export type Verdict = 'improves' | 'worsens' | 'not proven' | 'no change' | 'no data' | 'too few to tell'

/** The words of the benchmark for numbers that it shows and claims nothing about. */
export type Silence = 'not asked' | 'no verdict'

export type Evidence = 'executed' | 'recorded' | 'published' | 'unknown'

export type Stress = {
  withoutOne: number
  items: number
  otherSeeds: number
  seeds: number
  flipP: number
  flipAgrees: boolean
  robust: boolean
}

export type Paired = {
  n: number
  dropped: number
  verdict: Verdict
  /** Why nothing is claimed about these numbers. */
  silent?: Silence
  referenceTotal?: number
  candidateTotal?: number
  totalChange?: number
  medianChange?: number
  typicalChange?: number
  interval?: [number, number]
  better?: number
  worse?: number
  equal?: number
  signP?: number
  /** Items left after the ones that resemble each other are counted once. */
  independent?: number
  stress?: Stress
  says?: string
  /** Most items that moved went one way and the average may not have moved, so nothing is claimed. */
  mostOnly?: boolean
  /** The smallest real change that a test like this one would prove in 80 of 100 repeats. */
  visible?: number
}

export type Facts = { kept: number; wanted: number }

export type Pass = {
  passed: number
  total: number
  pct: number
  interval?: [number, number]
  totalOnly?: boolean
}

export type QualityVerdict = 'held' | 'better' | 'worse' | 'not proven'

/** The project that lost the largest share of its right answers, with the count of each side. */
export type ProjectLoss = { name: string; reference: Pass; candidate: Pass }

/** How often the job was still done on one side and the other. */
export type Quality = {
  name: string
  reference: Pass
  candidate: Pass
  difference: number
  interval?: [number, number]
  margin?: number
  verdict: QualityVerdict
  /** Why nothing is claimed about these counts. */
  silent?: Silence
  /** False when the check counted pairs on fewer than 35 projects, so it speaks of these jobs only. */
  general?: boolean
  /** What the numbers of the check say by themselves, also where a first part may not say it yet. */
  alone?: QualityVerdict
  /** Absent where no project has fewer right answers than before. */
  largestLoss?: ProjectLoss
}

export const STATES = [
  'saves-quality-held',
  'saves-quality-lost',
  'saves-quality-not-proven',
  'saves-quality-not-measured',
  'saving-not-proven',
  'too-few-to-tell',
  'no-change',
  'costs-more',
  'no-data',
  'no-saving-claimed',
] as const

/** The saving read together with the quality check. Only the first one is a win. */
export type State = (typeof STATES)[number]

export const SOURCE_KINDS = ['bench', 'project'] as const

export type SourceKind = (typeof SOURCE_KINDS)[number]

/** Who produced the numbers, which decides how far a reader can trust them. */
export type Source = { kind: SourceKind }

export type Harness = {
  board?: string
  concept?: string
  agent?: string
  model?: string
  tasks?: string
  runs?: string
  isolation?: string
  judge?: string
  quality?: string
  measuredBy?: string
  kind?: SourceKind
  independent: boolean
  date?: string
  example?: string
  sessions?: number
  sessionsUrl?: string
  provisional?: string
}

export type Exhibit = { title: string; item?: string; source?: string; file: string }

export type Role = 'baseline' | 'control' | 'candidate'

/** In how many runs the agent used the tool, and who counted; absent when nobody did. */
export type ToolRuns = { used: number; of: number; where: string }

export type Arm = {
  name: string
  role: Role
  why?: string
  toolRuns?: ToolRuns
  /** The text that the tool made stood in the request of every session. */
  pasted?: boolean
  version?: string
  /** Set for a side that we made ourselves. */
  ours?: true
}

export type Score = {
  n: number
  total: number
  mean: number
  median: number
  min?: number
  p25?: number
  p75?: number
  p90?: number
  max?: number
  change?: number
  interval?: [number, number]
}

/** The same sides on a subset of the items, when quality was checked on some of them only, so that saving and quality come from the same jobs. */
export type Part = {
  name: string
  checked: boolean
  items: number
  standings: (Standing & { state?: State })[]
}

/** One side of the experiment with its own scores. */
export type Standing = {
  arm: string
  role: Role
  quality: Record<string, Pass>
  scores: Record<string, Score>
}

export type Group = { name: string; metrics: Record<string, Paired>; facts?: Facts }

export const PER_RIGHT_VERDICTS = [
  'less per right result',
  'more per right result',
  'not proven',
  'too few to tell',
  'no right result',
  'no data',
] as const

/** What one right result takes on both sides; a side without any right result has no value. */
export type PerRight = {
  n: number
  dropped: number
  independent: number
  reference?: number
  candidate?: number
  change?: number
  interval?: [number, number]
  verdict: (typeof PER_RIGHT_VERDICTS)[number]
}

export type Comparison = {
  arm: string
  against: string
  thesis?: string
  metrics: Record<string, Paired>
  facts?: Facts
  exitCodesPreserved?: number
  state?: State
  outcomes: Quality[]
  groups: Group[]
  checked?: { items: string[]; metrics: Record<string, Paired> }
  /** By measure: tokens, cost and time; present on whole jobs with a check. */
  perRight?: Record<string, PerRight>
  /** Quality, price and time joined to one change; only for a tool against the agent alone. */
  weighted?: Weighted
}

export type Weighted = {
  /** Why there is no joined number. */
  withheld?: string
  attempts?: number
  price?: number
  time?: number
  change?: number
  interval?: [number, number]
}

/** One measured text: published as a file, or kept back for the reason that is given. */
export type TextRef = { file?: string; characters?: number; sha256?: string; withheld?: string }

/** How many facts an original holds, and how many each side still shows. */
export type Counted = { wanted: number; arms: Record<string, number> }

export type Item = {
  id: string
  slug: string
  title?: string
  /** What the source says about the item, such as why there was nothing to compare. */
  note?: string
  group?: string
  /** Items that resemble each other share a family, and a family counts once as evidence. */
  family?: string
  /** Whether the item keeps every run of a recording in which all sides started together. */
  paired: boolean
  /** The sessions of each side that have a price, also the ones that nobody could judge. */
  ran?: Record<string, number>
  exitCodes: Record<string, number>
  commands: Record<string, string>
  metrics: Record<string, Record<string, number>>
  facts?: Counted & { kinds?: Record<string, Counted> }
  outcomes: Record<string, Record<string, { passed: number; total: number }>>
  texts: Record<string, TextRef[]>
}

/** One measure of a case. `yesNo` marks a check, such as a list of points, that is never read as a number. */
export type MetricSpec = {
  name: string
  field?: string
  yesNo: boolean
  better: 'lower' | 'higher'
  except?: Record<string, string>
}

export type Overhead = { name: string; per: string; tokens: number }

export type Economics = {
  arm: string
  against: string
  savedPerItem?: number
  sessionOverhead?: number
  turnOverhead?: number
  breakEvenTurns: number | null
  netByTurns: [number, number][]
}

export type Claim = {
  arm: string
  against?: string
  metric: string
  stat?: string
  published: number
  recomputed?: number
  matches: boolean
  where?: string
}

/** A pinned download of a test; one of a release that is not out yet has no address. */
export type Input = { name: string; kind?: string; url?: string; pin?: string; unreleased?: true }

/** What the case file says today, which can be newer than the stored result. */
export type Declared = {
  block: Harness
  sides: Arm[]
  sentences: string[]
  arms: string[]
  measures: { name: string; check: boolean }[]
  items?: number
  limits?: string
  pins: Record<string, string>
  harness: Record<string, string>
  kind?: SourceKind
  sessions?: number
  sessionsUrl?: string
  provisional?: string
}

/** One thing a tool's project says the tool always does, and the items where it did not. */
export type Pledge = {
  name: string
  arm: string
  check: string
  quote: string
  source: string
  passed: number
  total: number
  broken: string[]
}

export type Case = {
  /** The command that a test of one command is about, such as "search in files". */
  fn?: string
  id: string
  tool: string
  /** The release that will make the tested program public; until then nobody can get it. A tool beside ours in the test has none. */
  publicWith?: string
  title: string
  question?: string
  limits?: string
  independentItems?: string
  declared?: Declared
  fromCaseFile?: boolean
  sidesFromItems?: boolean
  evidence: Evidence
  order: number
  harness: Harness
  exhibits: Exhibit[]
  pledges: Pledge[]
  standings: Standing[]
  parts: Part[]
  metrics: MetricSpec[]
  inputs: Input[]
  arms: Arm[]
  comparisons: Comparison[]
  overhead: Overhead[]
  economics: Economics[]
  claims: Claim[]
  items: Item[]
}
