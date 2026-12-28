import { answers, judged, speaker, type Answer } from '../../../src/data/answers.server.ts'
import { modelName } from '../../../src/data/model-name.ts'
import { ledger } from '../../../src/data/ledger.server.ts'
import type { Group, LedgerSide, Line } from '../../../src/data/ledger.ts'
import type { Case, State, Verdict } from '../../../src/data/model.ts'
import { switchOnOf, type SwitchOn } from '../../../src/data/short-outputs.server.ts'
import { seriesOf } from '../../../src/data/numbers.server.ts'
import { testPath } from '../../../src/data/paths.ts'
import type { Words } from '../../../src/data/status.ts'
import { caseOf, dataVersion } from '../../../src/data/store.server.ts'
import { timeOf } from '../../../src/data/time.ts'
import { neverUsed } from '../../../src/data/tool-use.ts'
import { suiteById, suites, type Awaited, type Suite } from '../../../src/suites.ts'
import { people } from '../people/data.server.ts'
import { KINDS, MEASURED, OF_A_TEXT, type KindId, type MeasureId } from './kinds.ts'

/** A test as a reader needs it beside a number: its name, where it is, the model and how many jobs. */
export type Origin = {
  name: Words
  href: string
  model?: string
  items: number
}

/** One measure of one tool, the reference first. A negative change is good news for the tool. */
export type Reading = {
  metric: string
  values: [number, number]
  verdict?: Verdict
  change: number
  /** The change of the typical item and where it probably lies, when the test has them. */
  typical?: number
  interval?: [number, number]
  /** Set when another test than the main one published this measure. */
  other?: Origin
}

/** A second check of the same jobs that the tool did worse on. */
export type Second = { name: string; values: [number, number] }

/** A tool whose jobs with a real agent have no result of ours yet. */
export type Waiting = { tool: string; kind: KindId; what: Words; awaited: Awaited }

export type Entry = {
  tool: string
  kind: KindId
  /** The author, for a skill that belongs to a person. */
  person?: string
  purpose: Words
  /** Set for a tool that we made. */
  own?: boolean
  /** The commands that a person may switch on; they have a test of their own. */
  switchOn?: SwitchOn
  /** What the tool does, in one plain sentence. */
  what: Words
  /** The main test. */
  test: string
  href: string
  tests: number
  main: Origin
  /** The main test compares texts that an agent would read. No agent did a job in it. */
  text: boolean
  measures: MeasureId[]
  /** The agent never used the tool in the main test, so its numbers say nothing about the tool. */
  unused: boolean
  /** The runs of the main test that used the tool, when it was not all of them. */
  runs?: { used: number; of: number }
  /** The other tests in which the tool was installed and never used. */
  idle: Words[]
  state?: State
  /** The state against the agent alone, when a simpler option gave the one above. */
  alone?: State
  /** What stands in the place of "without", when it is not the agent or the text alone. */
  yardstick?: Words
  /** The simpler option that gave the state, when it was not the reference. */
  control?: Words
  /** The items that came out the same against that simpler option. */
  unchanged?: number
  /** Quality held on fewer than 35 projects, so it is said of these jobs only. */
  onTheseJobs?: boolean
  second?: Second
  readings: Partial<Record<MeasureId, Reading>>
  /** Set while its jobs with a real agent have no result yet. */
  awaited?: Awaited
}

export type Found = {
  group: Group
  entry: Case
  side: LedgerSide
  reference: LedgerSide
  line: Line
  base: Line
}

export function foundIn(group: Group): Found[] {
  const suite = suiteById(group.suite)
  const side = suite && speaker(suite, group)
  const reference = group.sides.find((other) => other.role === 'baseline')
  const entry = suite && caseOf(suite, group.id, group.tool)
  const line = side?.lines[0]
  const base = reference?.lines[0]
  return side && reference && entry && line && base ? [{ group, entry, side, reference, line, base }] : []
}

export const originOf = ({ group, line }: Found): Origin => {
  const model = group.sides[0]?.model
  return {
    name: suiteById(group.suite)?.evals[group.id] ?? { en: group.name, 'pt-br': group.name },
    href: testPath(group.suite, group.tool, group.id),
    model: model && model !== 'none' ? modelName(model) : undefined,
    items: line.items,
  }
}

const VERDICTS: Partial<Record<string, Verdict>> = { better: 'improves', worse: 'worsens' }

export function readingOf(found: Found, measure: MeasureId): Reading | undefined {
  const { line, base, group, side, reference } = found
  if (measure === 'done' || measure === 'facts') {
    if (!line.quality || !base.quality) return undefined
    const values: [number, number] = [base.quality.pct, line.quality.pct]
    return {
      metric: '',
      values,
      verdict: VERDICTS[line.quality.verdict ?? ''],
      change: values[0] - values[1],
    }
  }
  const part = line.part && line.part === 'checked'
  const time = measure === 'time' ? timeOf(found.entry)?.metric : undefined
  const names = time ? [time] : MEASURED[measure]
  for (const series of seriesOf(group.id, part, group.tool)) {
    const own = series.sides.find(({ arm }) => arm === side.arm)
    const before = series.sides.find(({ arm }) => arm === reference.arm)?.spread?.mean
    const after = own?.spread?.mean
    if (!names.includes(series.metric) || !before || after === undefined) continue
    return {
      metric: series.metric,
      values: [before, after],
      verdict: own?.change?.verdict,
      change: (after / before - 1) * 100,
      typical: own?.change?.typical,
      interval: own?.change?.interval,
    }
  }
  return undefined
}

const attempts = ({ line }: Found): number => line.quality?.total ?? line.items

function readingsOf(measures: MeasureId[], main: Found, rest: Found[]): Entry['readings'] {
  const others = rest
    .filter(({ group, side }) => group.section === main.group.section && !neverUsed(side))
    .toSorted((a, b) => attempts(b) - attempts(a))
  return Object.fromEntries(
    measures.flatMap((measure) => {
      const own = readingOf(main, measure)
      if (own) return [[measure, own]]
      for (const found of others) {
        const reading = readingOf(found, measure)
        if (reading) return [[measure, { ...reading, other: originOf(found) }]]
      }
      return []
    }),
  )
}

function secondOf({ line, base }: Found): Second | undefined {
  const { second } = line
  return second?.worse && base.second
    ? { name: second.name, values: [base.second.pct, second.pct] }
    : undefined
}

function runsOf({ side: { toolRuns } }: Found): Entry['runs'] {
  return toolRuns && toolRuns.used < toolRuns.of ? { used: toolRuns.used, of: toolRuns.of } : undefined
}

const authorOf = (tool: string): string | undefined =>
  people().find(({ skills }) => skills.some(({ name }) => name === tool))?.name

function kindOf(suite: Suite, tool: string, person?: string): KindId {
  if (person) return 'people'
  const category = suite.categories.find(({ tools }) => tools.includes(tool))?.id
  return KINDS.find(({ id }) => id === category)?.id ?? 'files'
}

function awaitedOf(suite: Suite, tool: string, groups: Group[]): Awaited | undefined {
  const awaited = suite.awaited[tool]
  const done = groups.some(({ tool: other, section }) => other === tool && section === 'jobs')
  return awaited && !done ? { ...awaited, model: awaited.model && modelName(awaited.model) } : undefined
}

function entryOf(answer: Answer, groups: Group[]): Entry[] {
  const own = groups.filter(({ tool }) => tool === answer.tool)
  const [main, ...rest] = [
    ...own.filter(({ id }) => id === answer.eval.id),
    ...own.filter(({ id }) => id !== answer.eval.id),
  ].flatMap(foundIn)
  if (!main) return []
  const person = authorOf(answer.tool)
  const suite = suiteById(main.group.suite)!
  const id = kindOf(suite, answer.tool, person)
  const text = main.group.section !== 'jobs'
  const measures = text ? OF_A_TEXT : KINDS.find((other) => other.id === id)!.measures
  const { facts } = judged(main)
  return [
    {
      tool: answer.tool,
      kind: id,
      person,
      purpose: answer.purpose,
      own: suite.own.includes(answer.tool),
      switchOn: switchOnOf(answer.tool),
      what: suite.tools[answer.tool]?.what ?? answer.purpose,
      test: main.group.id,
      href: `/${main.group.suite}/${answer.tool}`,
      tests: answer.others.length + 1,
      main: originOf(main),
      text,
      measures,
      unused: neverUsed(main.side),
      runs: runsOf(main),
      idle: rest.filter(({ side }) => neverUsed(side)).map((found) => originOf(found).name),
      state: answer.state,
      alone: facts.versus?.state,
      yardstick: facts.yardstick,
      control: facts.versus?.control,
      unchanged: facts.versus?.unchanged,
      onTheseJobs: facts.quality?.general === false,
      second: secondOf(main),
      readings: readingsOf(measures, main, rest),
      awaited: awaitedOf(suite, answer.tool, own),
    },
  ]
}

/** Our own linter has a page of its own; no agent uses it in a test. */
const OWN = 'vxc'

type List = { entries: Entry[]; waiting: Waiting[] }

const waitingIn = (suite: Suite, listed: Entry[]): Waiting[] =>
  Object.keys(suite.awaited)
    .filter((tool) => listed.every((entry) => entry.tool !== tool))
    .toSorted((a, b) => a.localeCompare(b))
    .flatMap((tool) => {
      const awaited = awaitedOf(suite, tool, [])
      const spec = suite.tools[tool]
      const what = spec?.what ?? spec?.purpose
      return awaited && what ? [{ tool, kind: kindOf(suite, tool), what, awaited }] : []
    })

let known: ({ version: string } & List) | undefined

function list(): List {
  const version = dataVersion()
  if (known?.version !== version) {
    const { groups } = ledger(new URLSearchParams())
    const found = answers()
      .filter(({ tool }) => tool !== OWN)
      .flatMap((answer) => entryOf(answer, groups))
      .toSorted((a, b) => b.main.items - a.main.items || a.tool.localeCompare(b.tool))
    known = { version, entries: found, waiting: suites.flatMap((suite) => waitingIn(suite, found)) }
  }
  return known
}

/** One entry for each tool that an agent uses. The order is no ranking: the largest main test first, then the name. */
export const entries = (): Entry[] => list().entries

/** The tools that have no result of ours at all yet, by name. */
export const waiting = (): Waiting[] => list().waiting
