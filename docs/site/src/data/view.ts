import type { LanguageId } from '../languages.ts'
import { suiteById } from '../suites.ts'
import { labelOf } from './labels.ts'
import type {
  Case,
  Claim,
  Comparison,
  Economics,
  Evidence,
  Facts,
  Item,
  MetricSpec,
  Quality,
  Overhead,
  Paired,
  State,
} from './model.ts'
import { mainMetric } from './tools.ts'
import { kindOf, toneOf, type MetricKind, type Tone } from './verdict.ts'

/** One measured item on the change axis: the candidate divided by the reference. */
export type Dot = {
  id: string
  label: string
  ratio: number
  reference: number
  candidate: number
  href?: string
}

export type Name = Record<LanguageId, string>

export type Row = {
  key: string
  tool: string
  caseId: string
  caseTitle: string
  arm: string
  against: string
  thesis?: string
  names: { arm: Name; against: Name }
  metric: string
  better: 'lower' | 'higher'
  kind: MetricKind
  paired: Paired
  facts?: Facts
  evidence: Evidence
  state?: State
  tone: Tone
  dots: Dot[]
  scope?: Scope
  versus?: Versus
}

/** A comparison with another side than the untouched one: its words must name both, and never stand for the tool. */
export type Versus = {
  against: Record<LanguageId, string>
  base: Record<LanguageId, string>
  own?: State
}

/** Where quality was checked on some jobs only: the numbers above are theirs, and this says what the others showed. */
export type Scope = { checked: number; total: number; uncheckedChange?: number }

export function dotsOf(
  entry: Case,
  comparison: Pick<Comparison, 'arm' | 'against'>,
  metric: string,
  base: string,
  items: Item[] = entry.items,
): Dot[] {
  return items.flatMap((item) => {
    const values = item.metrics[metric]
    const reference = values?.[comparison.against]
    const candidate = values?.[comparison.arm]
    if (!reference || !candidate) return []
    const href = item.texts[comparison.arm] ? `${base}/${item.slug}` : undefined
    return [
      { id: item.id, label: item.title ?? item.id, ratio: candidate / reference, reference, candidate, href },
    ]
  })
}

function scopeOf(entry: Case, comparison: Comparison, metric: string, checked: number): Scope {
  const unchecked = entry.parts.find((part) => !part.checked)
  const baseline = entry.arms.find((arm) => arm.role === 'baseline')?.name
  const standing = unchecked?.standings.find((candidate) => candidate.arm === comparison.arm)
  return {
    checked,
    total: checked + (unchecked?.items ?? 0),
    uncheckedChange: comparison.against === baseline ? standing?.scores[metric]?.change : undefined,
  }
}

function nameOf(entry: Case, suiteId: string, arm: string): Name {
  const suite = suiteById(suiteId)
  return suite ? labelOf(suite, entry, arm) : { en: arm, 'pt-br': arm }
}

function versusOf(entry: Case, comparison: Comparison, suiteId: string): Versus | undefined {
  const suite = suiteById(suiteId)
  const baseline = entry.arms.find((arm) => arm.role === 'baseline')?.name
  if (!suite || !baseline || comparison.against === baseline) return undefined
  return {
    against: labelOf(suite, entry, comparison.against),
    base: labelOf(suite, entry, baseline),
    own: entry.comparisons.find((other) => other.arm === comparison.arm && other.against === baseline)?.state,
  }
}

export function rowOf(
  entry: Case,
  comparison: Comparison,
  suite: string,
  spec: MetricSpec | undefined = mainMetric(entry),
): Row | undefined {
  if (!spec) return undefined
  const paired = (comparison.checked ?? comparison).metrics[spec.name]
  if (!paired) return undefined
  const judged = comparison.checked ? new Set(comparison.checked.items) : undefined
  const items = judged ? entry.items.filter((item) => judged.has(item.id)) : entry.items
  return {
    key: `${entry.id}:${comparison.arm}:${comparison.against}:${spec.name}`,
    tool: entry.tool,
    caseId: entry.id,
    caseTitle: entry.title,
    arm: comparison.arm,
    against: comparison.against,
    thesis: comparison.thesis,
    names: { arm: nameOf(entry, suite, comparison.arm), against: nameOf(entry, suite, comparison.against) },
    metric: spec.name,
    better: spec.better,
    kind: kindOf(spec.name),
    paired,
    facts: kindOf(spec.name) === 'tokens' || spec === mainMetric(entry) ? comparison.facts : undefined,
    evidence: entry.evidence,
    state: comparison.state,
    tone: toneOf(paired, comparison.facts, comparison.state),
    dots: dotsOf(entry, comparison, spec.name, `/${suite}/${entry.tool}/${entry.id}`, items),
    scope: judged ? scopeOf(entry, comparison, spec.name, judged.size) : undefined,
    versus: versusOf(entry, comparison, suite),
  }
}

export type CaseView = {
  id: string
  title: string
  question?: string
  limits?: string
  evidence: Evidence
  items: number
  rows: (Row & {
    others: { metric: string; kind: MetricKind; paired: Paired }[]
    outcomes: Quality[]
    exitCodes?: number
  })[]
  overhead: Overhead[]
  economics: Economics[]
  claims: Claim[]
  names: Record<string, Name>
}

export function caseView(entry: Case, suite: string): CaseView {
  const primary = mainMetric(entry)
  return {
    id: entry.id,
    title: entry.title,
    question: entry.question,
    limits: entry.limits,
    evidence: entry.evidence,
    items: entry.items.length,
    rows: entry.comparisons.flatMap((comparison) => {
      const row = rowOf(entry, comparison, suite, primary)
      if (!row) return []
      const others = entry.metrics.flatMap((spec) => {
        const paired = (comparison.checked ?? comparison).metrics[spec.name]
        return spec === primary || spec.yesNo || !paired
          ? []
          : [{ metric: spec.name, kind: kindOf(spec.name), paired }]
      })
      return [{ ...row, others, outcomes: comparison.outcomes, exitCodes: comparison.exitCodesPreserved }]
    }),
    overhead: entry.overhead,
    economics: entry.economics,
    claims: entry.claims,
    names: Object.fromEntries(entry.arms.map((arm) => [arm.name, nameOf(entry, suite, arm.name)])),
  }
}
