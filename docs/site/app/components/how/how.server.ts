import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { briefFor } from '../../../src/data/briefs.server.ts'
import { modelName } from '../../../src/data/model-name.ts'
import type { Eval } from '../../../src/data/evals.server.ts'
import { evalList } from '../../../src/data/evals.server.ts'
import { firstPartOf } from '../../../src/data/first-part.ts'
import { labelOf } from '../../../src/data/labels.ts'
import { MEASURES } from '../../../src/data/measures.ts'
import type { Case, Comparison, Item } from '../../../src/data/model.ts'
import { referenceArm } from '../../../src/data/numbers.server.ts'
import { linkTo, proofOf } from '../../../src/data/proof.server.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import type { Words } from '../../../src/data/status.ts'
import { testPath } from '../../../src/data/paths.ts'
import { portugueseOf } from '../../../src/i18n/portuguese.ts'
import { dataRoot } from '../../../src/root.ts'
import { suites } from '../../../src/suites.ts'
import type { TabId } from './tabs.ts'

const suite = suites[0]!

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

const both = (text = ''): Words => ({ en: capital(text), 'pt-br': capital(portugueseOf(text) ?? text) })

const read = (path: string): string => {
  const file = join(dataRoot(), path)
  return existsSync(file) ? readFileSync(file, 'utf8') : ''
}

const caseIn = (id: string, tool?: string): Case | undefined => caseOf(suite, id, tool)

const comparisonOf = (entry: Case | undefined, arm: string, against: string): Comparison | undefined =>
  entry?.comparisons.find((found) => found.arm === arm && found.against === against)

/** How this page names the two plain ways to write the data of the TOON test. */
const SPACES: Record<string, Words> = {
  raw: { en: 'the original JSON', 'pt-br': 'o JSON original' },
  'jq-compact': { en: 'JSON without spaces', 'pt-br': 'JSON sem espaços' },
}

/** The change of one side against another on the measure that decides, with the range around it. */
function changeOf(id: string, arm: string, against: string) {
  const entry = caseIn(id)
  const [metric, score] = Object.entries(comparisonOf(entry, arm, against)?.metrics ?? {})[0] ?? []
  if (!entry || !metric || !score?.interval) return undefined
  return {
    id,
    tool: arm === entry.tool ? entry.tool : undefined,
    name: SPACES[arm] ?? labelOf(suite, entry, arm),
    against: SPACES[against] ?? labelOf(suite, entry, against),
    measure: MEASURES[metric]?.name ?? { en: metric, 'pt-br': metric },
    typical: score.typicalChange ?? 0,
    range: score.interval,
    verdict: score.verdict,
    better: score.better ?? 0,
    worse: score.worse ?? 0,
    title: suite.evals[id] ?? { en: entry.title, 'pt-br': entry.title },
    items: score.n ?? entry.items.length,
    independent: (score.better ?? 0) + (score.worse ?? 0) + (score.equal ?? 0),
    page: testPath(suite.id, entry.tool, entry.id),
  }
}

export type Change = NonNullable<ReturnType<typeof changeOf>>

/** How many jobs a complete test compares: one without and one with the tool each time. */
const pairsIn = ({ comparisons }: Pick<Case, 'comparisons'>): number =>
  Math.max(0, ...comparisons.flatMap(({ outcomes }) => outcomes.map(({ candidate }) => candidate.total)))

type Tested = { tool: string; first: boolean } & Pick<Case, 'comparisons'>

/** The fewest and the most pairs that a tool has in its largest complete test, as the recordings say them. */
export function pairsOf(tests: Tested[]): [number, number] | undefined {
  const most = new Map<string, number>()
  for (const { tool, first, ...test } of tests)
    if (!first) most.set(tool, Math.max(most.get(tool) ?? 0, pairsIn(test)))
  const counts = [...most.values()].filter((count) => count > 0)
  return counts.length > 0 ? [Math.min(...counts), Math.max(...counts)] : undefined
}

/** The plan of the jobs with Claude. The waiting ends when the first eval with whole jobs has a result. */
function plan() {
  const model = Object.values(suite.awaited).find((test) => test.model)?.model
  const file = 'sessions/README.md'
  const jobs = evalList().filter(({ section }) => section === 'jobs')
  return {
    tools: Object.entries(suite.awaited).flatMap(([tool, test]) => (test.model ? [tool] : [])),
    pairs: pairsOf(
      jobs.flatMap(({ id, tool }) => {
        const entry = caseIn(id, tool)
        if (!entry) return []
        const { comparisons, harness, declared } = entry
        const first = firstPartOf(harness.provisional ?? declared?.provisional) !== undefined
        return { tool, first, comparisons }
      }),
    ),
    model: model ? modelName(model) : undefined,
    done: jobs.length > 0,
    file: existsSync(join(dataRoot(), file)) ? linkTo(suite, file).url : undefined,
  }
}

export type Plan = ReturnType<typeof plan>

const shareIn = (item: Item, check: string | undefined, arm: string): number | null => {
  const result = check ? item.outcomes[check]?.[arm] : undefined
  if (result && result.total > 0) return result.passed / result.total
  const kept = item.facts?.arms[arm]
  return item.facts && item.facts.wanted > 0 && kept !== undefined ? kept / item.facts.wanted : null
}

/**
 * The drawing of an eval: how much of each job a side got right, and the total where it is known. Jobs without a
 * check are counted apart when the others have one.
 */
function drawing(entry: Case) {
  const check = entry.standings.flatMap((standing) => Object.keys(standing.quality))[0]
  const reference = referenceArm(suite, entry)
  const known = (item: Item, arm: string) => typeof shareIn(item, check, arm) === 'number'
  const sides = entry.arms.filter(({ name }) => entry.items.some((item) => known(item, name)))
  const checked = entry.items.filter((item) => sides.every(({ name }) => known(item, name)))
  const items = sides.length > 0 ? checked : entry.items
  const strips = entry.arms
    .toSorted((a, b) => Number(b.name === reference) - Number(a.name === reference))
    .map(({ name, role }) => {
      const total = check
        ? entry.standings.find((standing) => standing.arm === name)?.quality[check]
        : undefined
      return {
        arm: name,
        own: role === 'candidate',
        name: labelOf(suite, entry, name),
        shares: items.map((item) => shareIn(item, check, name)),
        passed: total?.passed,
        total: total?.total,
      }
    })
  return { strips, unchecked: entry.items.length - items.length }
}

const opened = (found: Eval, entry: Case) => {
  const brief = briefFor(found.id, found.tool)
  return {
    id: found.id,
    tool: found.tool,
    name: found.name,
    question: brief?.question ?? both(found.question),
    how: brief?.how ?? both(found.concept),
    open: brief?.open ?? both(found.limits),
    check: brief?.check,
    judge: both(found.judge),
    tasks: both(found.tasks),
    runs: both(found.runs),
    page: found.page,
    command: found.replay[0]?.command ?? '',
    files: found.files,
    ...drawing(entry),
    items: found.items,
  }
}

export type Opened = ReturnType<typeof opened>

const ORDER = Object.keys(suite.tools)

const place = (tool: string): number => (ORDER.includes(tool) ? ORDER.indexOf(tool) : ORDER.length)

/** The address of the jobs with Claude while they have no result. */
export const WAITING = 'claude'

/** Every eval as a short row, and the opened one with everything a reader needs to judge it. */
function evals(id: string | undefined) {
  const all = evalList().toSorted((a, b) => place(a.tool) - place(b.tool))
  const claude = plan()
  const waits = !claude.done
  if (id === WAITING && !waits) return undefined
  const keyOf = (entry: Eval) =>
    all.some((other) => other.id === entry.id && other.tool !== entry.tool)
      ? `${entry.id}-${entry.tool}`
      : entry.id
  const found = id && id !== WAITING ? all.find((entry) => keyOf(entry) === id) : waits ? undefined : all[0]
  if (id && id !== WAITING && !found) return undefined
  const entry = found && caseIn(found.id, found.tool)
  return {
    chosen: Boolean(id),
    plan: waits ? claude : undefined,
    kinds: (['jobs', 'pieces', 'instrument'] as const).map((kind) => ({
      kind,
      entries: all
        .filter((candidate) => candidate.section === kind)
        .map((one) => ({ id: keyOf(one), tool: one.tool, name: one.name, items: one.items })),
    })),
    opened: found && entry ? { ...opened(found, entry), id: keyOf(found) } : undefined,
  }
}

export type EvalsData = NonNullable<ReturnType<typeof evals>>

/** How much of the information of the original a side kept, over every job of an eval. */
function keptOf(id: string, arm: string, against: string) {
  const entry = caseIn(id)
  const outcome = comparisonOf(entry, arm, against)?.outcomes[0]
  if (!entry || !outcome) return []
  const { passed, total } = outcome.candidate
  return [{ id, tool: entry.tool, name: labelOf(suite, entry, arm), passed, total }]
}

const pairOf = (tool: Change | undefined, simple: Change | undefined) =>
  tool && simple ? { tool, simple } : undefined

function fair() {
  const verdicts = evalList()
    .filter((entry) => entry.section !== 'instrument')
    .flatMap(({ id, tool }) => {
      const entry = caseIn(id, tool)
      if (!entry) return []
      const reference = referenceArm(suite, entry)
      return entry.arms.flatMap((arm) => {
        const score = Object.values(comparisonOf(entry, arm.name, reference)?.metrics ?? {})[0]
        return arm.role === 'candidate' && score ? [score.verdict] : []
      })
    })
  const saved = verdicts.filter((verdict) => verdict === 'improves').length
  const cost = verdicts.filter((verdict) => verdict === 'worsens').length
  return {
    results: { saved, cost, open: verdicts.length - saved - cost },
    kept: [...keptOf('toon-json', 'toon', 'raw'), ...keptOf('rtk-commands', 'rtk', 'raw')],
    simple: pairOf(changeOf('toon-json', 'toon', 'raw'), changeOf('toon-json', 'jq-compact', 'raw')),
    links: { rules: linkTo(suite, 'docs/METHOD.md').url },
  }
}

export type Fair = ReturnType<typeof fair>

/** How many jobs of an eval come from each source. */
function families(id: string) {
  const sizes = new Map<string, number>()
  for (const family of read(`results/${id}.json`).match(/"family": *"[^"]+"/g) ?? [])
    sizes.set(family, (sizes.get(family) ?? 0) + 1)
  return [...sizes.values()].toSorted((a, b) => b - a)
}

function numbers() {
  return {
    ranges: [
      changeOf('toon-json', 'toon', 'raw'),
      changeOf('toon-json', 'yaml', 'raw'),
      changeOf('toon-json', 'yaml', 'jq-compact'),
    ].flatMap((change) => change ?? []),
    fewest: Number(read('internal/stats/stats.go').match(/const FewestItems = (\d+)/)?.[1] ?? 6),
    groups: families('html-to-markdown'),
    links: {
      method: linkTo(suite, 'docs/METHOD.md').url,
      intervals: linkTo(suite, 'docs/INTERVALS.md').url,
    },
  }
}

export type Numbers = ReturnType<typeof numbers>

function proof() {
  const all = evalList()
  const example = all.find((entry) => entry.id === 'toon-json') ?? all[0]
  if (!example) return undefined
  const commit = (hash: string) => `${suite.repository}/commit/${hash}`
  return {
    tool: example.tool,
    name: example.name,
    command: example.replay[0]?.command ?? '',
    files: {
      case: example.files.case,
      result: example.files.result,
      index: proofOf(suite, 'results/index.json'),
      recount: linkTo(suite, 'recount/README.md'),
    },
    commits: { broken: commit('134224b'), range: commit('4ca8bd7'), reports: commit('2274b9a') },
  }
}

export type ProofData = NonNullable<ReturnType<typeof proof>>

/** What one tab of the page needs, and nothing for the others; undefined when the address names nothing. */
export function howData(tab: TabId, id: string | undefined) {
  if (id && tab !== 'evals') return undefined
  const shared = { method: linkTo(suite, 'docs/METHOD.md').url }
  if (tab === 'idea') return { ...shared, tab, plan: plan() }
  if (tab === 'evals') {
    const found = evals(id)
    return found && { ...shared, tab, evals: found }
  }
  if (tab === 'fair') return { ...shared, tab, fair: fair() }
  if (tab === 'numbers') return { ...shared, tab, numbers: numbers() }
  const found = proof()
  return found && { ...shared, tab, proof: found }
}
