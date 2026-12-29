import { suiteById, suites, type Suite } from '../suites.ts'
import { FIRST_CHECK } from './answers.ts'
import { inBoards } from './boards.server.ts'
import { labelOf } from './labels.ts'
import {
  METRIC_COLUMNS,
  type Filter,
  type Group,
  type Ledger,
  type LedgerSide,
  type Line,
  type MetricColumn,
  type Second,
  type Section,
} from './ledger.ts'
import {
  SOURCE_KINDS,
  type Case,
  type Paired,
  type Part,
  type Role,
  type Source,
  type Standing,
  type State,
} from './model.ts'
import { modelName } from './model-name.ts'
import { slugOf } from './parse.ts'
import { hides } from './verdict.ts'
import { testPath } from './paths.ts'
import { timeOf } from './time.ts'
import { didByModel } from './whole-jobs.ts'

const PATTERN: Record<MetricColumn, RegExp[]> = {
  cost: [/cost/i],
  tokens: [/^tokens$/i, /input tokens/i, /tokens given/i, /output tokens/i, /^all tokens$/i],
  lines: [/^lines$/i, /code size/i],
  steps: [/turns|steps/i],
  time: [/latency|duration|time/i],
}

const ROLE_ORDER: Record<Role, number> = { baseline: 0, control: 1, candidate: 2 }

const JOB = { en: 'per job', 'pt-br': 'por tarefa' }

/** The measure of a column: for tokens, the one that the claims of the case are about comes first. */
function metricFor(column: MetricColumn, entry: Case): string | undefined {
  const time = column === 'time' ? timeOf(entry)?.metric : undefined
  if (time) return time
  const names = entry.metrics.filter((metric) => !metric.yesNo).map((metric) => metric.name)
  const matching = PATTERN[column].flatMap((pattern) => names.filter((name) => pattern.test(name)))
  if (column !== 'tokens') return matching[0]
  const claimed = entry.claims.map((claim) => claim.metric)
  const written = matching.includes('output tokens') ? 'output tokens' : undefined
  return (
    claimed.find((name) => matching.includes(name)) ??
    written ??
    names.find((name) => matching.includes(name))
  )
}

/** Which way most items went, where they moved and the average may not have. */
export const mostOnlyOf = (paired: Paired | undefined): 'better' | 'worse' | undefined => {
  if (!paired?.mostOnly) return undefined
  return (paired.worse ?? 0) > (paired.better ?? 0) ? 'worse' : 'better'
}

function measures(entry: Case, standing: Standing, paired: Record<string, Paired>): Line['measures'] {
  return Object.fromEntries(
    METRIC_COLUMNS.flatMap((column) => {
      const metric = metricFor(column, entry)
      const score = metric ? standing.scores[metric] : undefined
      return metric && score
        ? [
            [
              column,
              {
                metric,
                value: score.mean,
                change: score.change,
                interval: score.interval,
                verdict: paired[metric]?.verdict,
                says: paired[metric]?.says,
                equal: paired[metric]?.equal,
                mostOnly: mostOnlyOf(paired[metric]),
                visible: paired[metric]?.visible,
              },
            ],
          ]
        : []
    }),
  )
}

const baselineOf = (entry: Case): string | undefined =>
  entry.arms.find((arm) => arm.role === 'baseline')?.name

const qualityNameOf = (entry: Case): string | undefined =>
  entry.standings.flatMap((standing) => Object.keys(standing.quality))[0]

/** The first step of a strict check where there is one, else the other check on which the shown sides differ most. */
function secondName(entry: Case, standings: Standing[]): string | undefined {
  const primary = qualityNameOf(entry)
  const reference = standings.find((standing) => standing.role === 'baseline')
  if (!reference) return undefined
  if (FIRST_CHECK in reference.quality) return FIRST_CHECK
  const gap = (name: string): number =>
    Math.max(
      ...standings.map((standing) =>
        Math.abs((standing.quality[name]?.pct ?? 0) - (reference.quality[name]?.pct ?? 0)),
      ),
    )
  return Object.keys(reference.quality)
    .filter((name) => name !== primary && gap(name) > 0)
    .toSorted((a, b) => gap(b) - gap(a))[0]
}

function secondOf(suite: Suite, entry: Case, standing: Standing, name?: string): Second | undefined {
  const own = name ? standing.quality[name] : undefined
  if (!name || !own) return undefined
  const reference = entry.standings.find((candidate) => candidate.role === 'baseline')?.quality[name]
  const said = entry.comparisons
    .find(({ arm, against: other }) => arm === standing.arm && other === referenceOf(suite, entry))
    ?.outcomes.find((outcome) => outcome.name === name)
  return {
    ...own,
    name,
    worse: reference !== undefined && own.pct < reference.pct,
    verdict: said?.silent ?? said?.verdict,
  }
}

const referenceOf = (suite: Suite, entry: Case): string | undefined =>
  suite.reference[entry.id] ?? baselineOf(entry)

/** From worst to best: a side is only as good as its weakest comparison with the reference or with a control. */
const SEVERITY: State[] = [
  'costs-more',
  'saves-quality-lost',
  'no-data',
  'no-change',
  'saving-not-proven',
  'saves-quality-not-proven',
  'saves-quality-not-measured',
  'saves-quality-held',
  'no-saving-claimed',
]

function stateOf(entry: Case, arm: string, reference: string | undefined): State | undefined {
  const yardsticks = new Set([
    reference,
    ...entry.arms.filter((other) => other.role !== 'candidate').map((other) => other.name),
  ])
  const own = entry.comparisons.filter((c) => c.arm === arm && yardsticks.has(c.against))
  if (!own.some((c) => c.against === reference)) return undefined
  return own.flatMap((c) => c.state ?? []).toSorted((a, b) => SEVERITY.indexOf(a) - SEVERITY.indexOf(b))[0]
}

/** The scores of one side, with the change read against the reference the table shows. */
function against(entry: Case, standing: Standing, reference: string | undefined): Standing {
  if (reference === baselineOf(entry)) return standing
  const found = entry.comparisons.find((c) => c.arm === standing.arm && c.against === reference)
  const scores = Object.fromEntries(
    Object.entries(standing.scores).map(([metric, score]) => {
      const paired = found?.metrics[metric]
      return [metric, Object.assign({}, score, { change: paired?.typicalChange, interval: paired?.interval })]
    }),
  )
  return Object.assign({}, standing, { scores })
}

function lineOf(
  suite: Suite,
  entry: Case,
  standing: Standing,
  state: State | undefined,
  items: number,
  part?: Part,
): Line {
  const reference = referenceOf(suite, entry)
  const comparison = entry.comparisons.find((c) => c.arm === standing.arm && c.against === reference)
  const name = qualityNameOf(entry)
  const own = name ? standing.quality[name] : undefined
  const check = comparison?.outcomes.find((o) => o.name === name)
  const paired = part
    ? comparison?.groups.find((group) => group.name === part.name)?.metrics
    : comparison?.metrics
  return {
    part: part && (part.checked ? 'checked' : 'unchecked'),
    state,
    losesFacts: hides(comparison?.facts),
    quality: own && {
      ...own,
      verdict: check?.verdict,
      general: check?.general,
      unasked: check?.silent !== undefined,
    },
    qualityName: name,
    measures: measures(entry, against(entry, standing, reference), paired ?? {}),
    items,
  }
}

function linesOf(suite: Suite, entry: Case, arm: string): Line[] {
  if (entry.parts.length > 0)
    return entry.parts.flatMap((part) => {
      const standing = part.standings.find((candidate) => candidate.arm === arm)
      return standing ? [lineOf(suite, entry, standing, standing.state, part.items, part)] : []
    })
  const standing = entry.standings.find((candidate) => candidate.arm === arm)
  if (!standing) return []
  const jobs = Object.values(standing.scores)[0]?.n ?? entry.items.length
  return [lineOf(suite, entry, standing, stateOf(entry, arm, referenceOf(suite, entry)), jobs)]
}

/** Who ran a test: this benchmark, or the project of a tool that is ours. */
export const sourceOf = (entry: Case): Source => ({
  kind: entry.harness.kind === 'project' ? 'project' : 'bench',
})

/** The numbers of "9 to 10 per job and side"; a single one is the fewest and the most. */
function runsOf(said = ''): LedgerSide['runs'] {
  const [, from, to = from] = /^(\d+)(?: to (\d+))?/.exec(said) ?? []
  return from === undefined ? undefined : [Number(from), Number(to)]
}

function sideOf(suite: Suite, entry: Case, standing: Standing): LedgerSide {
  const reference = referenceOf(suite, entry)
  const role =
    standing.arm === reference ? 'baseline' : standing.role === 'candidate' ? 'candidate' : 'control'
  const { toolRuns, pasted } = entry.arms.find((arm) => arm.name === standing.arm) ?? {}
  return {
    key: `${entry.id}:${standing.arm}`,
    arm: standing.arm,
    label: labelOf(suite, entry, standing.arm),
    role,
    lines: linesOf(suite, entry, standing.arm),
    runs: runsOf(entry.harness.runs),
    model: entry.harness.model && modelName(entry.harness.model),
    toolRuns,
    ...(pasted && { pasted }),
    source: sourceOf(entry),
    measuredBy: entry.harness.measuredBy,
    date: entry.harness.date,
    proof: testPath(suite.id, entry.tool, entry.id),
  }
}

const decidingOf = (sides: LedgerSide[]): MetricColumn =>
  (['cost', 'tokens', 'lines', 'time'] as const).find((column) =>
    sides.some((side) => side.lines.some((line) => line.measures[column])),
  ) ?? 'cost'

/** Comparison rows for one test, optionally including every level. */
export function groupOf(suite: Suite, entry: Case, section: Section, all = false): Group {
  const guest = suite.guests[entry.id]?.includes(entry.tool)
  const headline = section === 'jobs' && !guest ? suite.headline[entry.id] : undefined
  const reference = referenceOf(suite, entry)
  const rank = (standing: Standing): number =>
    standing.arm === reference ? 0 : ROLE_ORDER[standing.role === 'baseline' ? 'control' : standing.role]
  const standings = entry.standings
    .filter((standing) => all || !headline || headline.includes(standing.arm))
    .toSorted((a, b) => rank(a) - rank(b))
  const second = secondName(entry, standings)
  const sides = standings.map((standing) => {
    const side = sideOf(suite, entry, standing)
    const check = secondOf(suite, entry, standing, second)
    return Object.assign(side, { lines: side.lines.map((line) => Object.assign(line, { second: check })) })
  })
  const board = slugOf(entry.harness.board ?? entry.tool)
  return {
    section,
    source: sourceOf(entry),
    detail: entry.harness.measuredBy,
    suite: suite.id,
    tool: entry.tool,
    id: entry.id,
    name: entry.title,
    idea: section === 'pieces' ? entry.harness.concept : undefined,
    quality: qualityNameOf(entry),
    unit: suite.units[entry.id] ?? suite.units[board] ?? JOB,
    deciding: decidingOf(sides),
    sides,
  }
}

const judged = (entry: Case): boolean => didByModel(entry) && qualityNameOf(entry) !== undefined

/** Whole jobs first, by tool; then every isolated test, by board. */
function groupsOf(suite: Suite): Group[] {
  const cases = inBoards(suite).toSorted((a, b) => a.order - b.order)
  const tools = [...new Set(cases.map((entry) => entry.tool))]
  const boards = [...new Set(cases.map((entry) => entry.harness.board ?? entry.tool))]
  const jobs = cases.filter(judged).toSorted((a, b) => tools.indexOf(a.tool) - tools.indexOf(b.tool))
  const pieces = cases
    .filter((entry) => !judged(entry))
    .toSorted((a, b) => boards.indexOf(a.harness.board ?? a.tool) - boards.indexOf(b.harness.board ?? b.tool))
  return jobs
    .map((entry) => groupOf(suite, entry, 'jobs'))
    .concat(pieces.map((entry) => groupOf(suite, entry, 'pieces')))
}

/** The rows of every test a tool takes part in, for the top of its own page. */
export function toolGroups(suiteId: string, tool: string): Group[] {
  const suite = suiteById(suiteId)
  return suite ? groupsOf(suite).filter((entry) => entry.tool === tool) : []
}

/** The whole benchmark as one table: every test a group, every side a row, narrowed by what the address asks for. */
export function ledger(query: URLSearchParams, suiteId?: string): Ledger {
  const chosen = suiteById(suiteId)
  const groups = (chosen ? [chosen] : suites).flatMap(groupsOf)
  const tools = [...new Set(groups.map((entry) => entry.tool))]
  const filter: Filter = {
    tool: tools.find((tool) => tool === query.get('tool')),
    by: SOURCE_KINDS.find((kind) => kind === query.get('by')),
    view: query.get('view') === 'chart' ? 'chart' : 'table',
  }
  const shown = groups
    .filter((entry) => !filter.tool || entry.tool === filter.tool)
    .flatMap((entry) => {
      const sides = entry.sides.filter((side) => !filter.by || side.source.kind === filter.by)
      return sides.length > 0 ? [{ ...entry, sides }] : []
    })
  const present = new Set(groups.flatMap((entry) => entry.sides.map((side) => side.source.kind)))
  return { groups: shown, tools, sources: SOURCE_KINDS.filter((kind) => present.has(kind)), filter }
}
