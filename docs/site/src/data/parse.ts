import { firstPartOf } from './first-part.ts'
import {
  SOURCE_KINDS,
  STATES,
  type Arm,
  type SourceKind,
  type Exhibit,
  type Harness,
  type Part,
  type Pledge,
  type Pass,
  type ProjectLoss,
  type Quality,
  type QualityVerdict,
  type Role,
  type Score,
  type Silence,
  type Standing,
  type Case,
  type Claim,
  type Comparison,
  type Counted,
  type Economics,
  type Evidence,
  type Facts,
  type Group,
  type Input,
  type Item,
  type MetricSpec,
  type Overhead,
  type Paired,
  type Stress,
  type TextRef,
  type Verdict,
  PER_RIGHT_VERDICTS,
  type PerRight,
  type ToolRuns,
  type Weighted,
} from './model.ts'
import { partsOf } from './parts.ts'

type Raw = Record<string, unknown>

const isRaw = (value: unknown): value is Raw =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
export const obj = (value: unknown): Raw => (isRaw(value) ? value : {})
export const list = (value: unknown): unknown[] => (Array.isArray(value) ? value : [])
export const text = (value: unknown): string | undefined =>
  typeof value === 'string' && value !== '' ? value : undefined
export const num = (value: unknown): number | undefined =>
  typeof value === 'number' && Number.isFinite(value) ? value : undefined
const count = (value: unknown): number => num(value) ?? 0
const entries = <T>(value: unknown, map: (entry: unknown, key: string) => T | undefined): Record<string, T> =>
  Object.fromEntries(
    Object.entries(obj(value)).flatMap(([key, entry]) => {
      const mapped = map(entry, key)
      return mapped === undefined ? [] : [[key, mapped]]
    }),
  )

const VERDICTS: Verdict[] = ['improves', 'worsens', 'not proven', 'no change', 'no data', 'too few to tell']
const SILENT: Silence[] = ['not asked', 'no verdict']
const EVIDENCE: Evidence[] = ['executed', 'recorded', 'published']

function silent(value: unknown): { silent: Silence } | undefined {
  const word = SILENT.find((known) => known === value)
  return word && { silent: word }
}

function stress(value: unknown): Stress | undefined {
  const raw = obj(value)
  if (num(raw['items']) === undefined) return undefined
  return {
    withoutOne: count(raw['same_without_one_item']),
    items: count(raw['items']),
    otherSeeds: count(raw['same_with_other_seeds']),
    seeds: count(raw['seeds']),
    flipP: count(raw['flip_test_p']),
    flipAgrees: raw['flip_test_agrees'] === true,
    robust: raw['robust'] === true,
  }
}

function paired(value: unknown): Paired {
  const raw = obj(value)
  const interval = list(raw['ci95_pct']).map(num)
  const [low, high] = interval
  return {
    n: count(raw['n']),
    dropped: count(raw['dropped']),
    independent: num(raw['independent']),
    verdict: VERDICTS.find((v) => v === raw['verdict']) ?? 'no data',
    ...silent(raw['verdict']),
    referenceTotal: num(raw['reference_total']),
    candidateTotal: num(raw['candidate_total']),
    totalChange: num(raw['total_change_pct']),
    medianChange: num(raw['median_change_pct']),
    typicalChange: num(raw['geomean_change_pct']),
    interval: low !== undefined && high !== undefined ? [low, high] : undefined,
    better: num(raw['better']),
    worse: num(raw['worse']),
    equal: num(raw['equal']),
    signP: num(raw['sign_test_p']),
    stress: stress(raw['stress']),
    says: text(raw['says']),
    mostOnly: raw['most_only'] === true && text(obj(raw['settled'])['lost_to']) === undefined,
    visible: num(raw['visible_pct']),
  }
}

function facts(kept: unknown, wanted: unknown): Facts | undefined {
  const k = num(kept)
  const w = num(wanted)
  return k === undefined || w === undefined || w === 0 ? undefined : { kept: k, wanted: w }
}

const range = (value: unknown): [number, number] | undefined => {
  const [low, high] = list(value).map(num)
  return low !== undefined && high !== undefined ? [low, high] : undefined
}

function pass(value: unknown): Pass | undefined {
  const raw = obj(value)
  const passed = num(raw['passed'])
  const total = num(raw['total'])
  if (passed === undefined || total === undefined || total === 0) return undefined
  return {
    passed,
    total,
    pct: num(raw['pct']) ?? (passed / total) * 100,
    interval: range(raw['ci95_pct']),
    totalOnly: raw['total_only'] === true,
  }
}

const QUALITY: QualityVerdict[] = ['held', 'better', 'worse', 'not proven']

function projectLoss(value: unknown): ProjectLoss | undefined {
  const raw = obj(value)
  const name = text(raw['name'])
  const reference = pass(raw['reference'])
  const candidate = pass(raw['candidate'])
  return name && reference && candidate ? { name, reference, candidate } : undefined
}

function quality(value: unknown, name: string): Quality | undefined {
  const raw = obj(value)
  const largestLoss = projectLoss(obj(raw['pairs'])['largest_loss'])
  const reference = pass(raw['reference'])
  const candidate = pass(raw['candidate'])
  if (!reference || !candidate) return undefined
  return {
    name,
    reference,
    candidate,
    difference: num(raw['difference_points']) ?? candidate.pct - reference.pct,
    interval: range(raw['ci95_points']),
    margin: num(raw['margin_points']),
    verdict: QUALITY.find((v) => v === raw['verdict']) ?? 'not proven',
    ...silent(raw['verdict']),
    general: raw['pairs'] === undefined ? undefined : obj(raw['pairs'])['general'] === true,
    alone: QUALITY.find((verdict) => verdict === obj(raw['pairs'])['alone']),
    ...(largestLoss && { largestLoss }),
  }
}

/** Who measured, as the case file names it. */
export function kindFrom(value: unknown): SourceKind | undefined {
  if (value === 'this-bench') return 'bench'
  return SOURCE_KINDS.find((kind) => kind === value)
}

/** The harness block of a result or of a case file. */
export function harness(value: unknown): Harness {
  const raw = obj(value)
  return {
    board: text(raw['board']),
    concept: text(raw['concept']),
    agent: text(raw['agent']),
    model: text(raw['model']),
    tasks: text(raw['tasks']),
    runs: text(raw['runs']),
    isolation: text(raw['isolation']),
    judge: text(raw['judge']),
    quality: text(raw['quality']),
    measuredBy: text(raw['measured_by']),
    kind: kindFrom(raw['measured_by_kind']),
    sessions: num(raw['sessions']),
    sessionsUrl: text(raw['sessions_url']),
    provisional: text(raw['provisional']),
    independent: raw['independent'] === true,
    date: text(raw['date']),
    example: text(raw['example']),
  }
}

function exhibit(value: unknown): Exhibit | undefined {
  const raw = obj(value)
  const title = text(raw['title'])
  const file = text(obj(raw['text'])['file'])
  if (!title || !file) return undefined
  return { title, file, item: text(raw['item']), source: text(raw['source']) }
}

function part(value: unknown): Part | undefined {
  const raw = obj(value)
  const name = text(raw['name'])
  const standings = keep(raw['standings'], (entry) => {
    const found = standing(entry)
    return found ? { ...found, state: STATES.find((s) => s === obj(entry)['state']) } : undefined
  })
  return name && standings.length > 0
    ? { name, checked: raw['checked'] === true, items: count(raw['items']), standings }
    : undefined
}

function pledge(value: unknown): Pledge | undefined {
  const raw = obj(value)
  const [name, arm, quote, source] = [raw['name'], raw['arm'], raw['words'], raw['where']].map(text)
  const [passed, total] = [num(raw['passed']), num(raw['total'])]
  if (!name || !arm || !quote || !source || passed === undefined || total === undefined) return undefined
  return {
    name,
    arm,
    quote,
    source,
    passed,
    total,
    check: text(raw['check']) ?? '',
    broken: keep(raw['broken'], text),
  }
}

const roleOf = (value: unknown): Role => (value === 'baseline' || value === 'control' ? value : 'candidate')

/** One side as a result or a case file names it. */
function toolRuns(value: unknown): ToolRuns | undefined {
  const raw = obj(value)
  const [used, of] = [num(raw['used']), num(raw['of'])]
  return used === undefined || of === undefined ? undefined : { used, of, where: text(raw['where']) ?? '' }
}

export function armOf(value: unknown): Arm | undefined {
  const raw = obj(value)
  const name = text(raw['name'])
  return name
    ? {
        name,
        role: roleOf(raw['role']),
        why: text(raw['why']),
        toolRuns: toolRuns(raw['tool_runs']),
        ...(text(raw['pasted']) && { pasted: true }),
        version: text(obj(raw['tool'])['version']),
        ...(raw['ours'] === true && { ours: true as const }),
      }
    : undefined
}

/** The numbers of one side for one measure. A measure that no example has is written as zero and is none. */
function score(value: unknown): Score | undefined {
  const raw = obj(value)
  const n = num(raw['n'])
  const total = num(raw['total'])
  const mean = num(raw['mean'])
  if (!n || total === undefined || mean === undefined) return undefined
  return {
    n,
    total,
    mean,
    median: num(raw['median']) ?? mean,
    min: num(raw['min']),
    p25: num(raw['p25']),
    p75: num(raw['p75']),
    p90: num(raw['p90']),
    max: num(raw['max']),
    change: num(raw['change_pct']),
    interval: range(raw['ci95_pct']),
  }
}

function standing(value: unknown): Standing | undefined {
  const raw = obj(value)
  const name = text(raw['arm'])
  if (!name) return undefined
  return {
    arm: name,
    role: roleOf(raw['role']),
    quality: entries(raw['quality'], pass),
    scores: entries(raw['scores'], score),
  }
}

function group(value: unknown, name: string): Group {
  const raw = obj(value)
  const metrics = Object.fromEntries(
    Object.entries(raw)
      .filter(([key]) => key !== 'facts_kept' && key !== 'facts_wanted')
      .map(([key, entry]) => [key, paired(entry)]),
  )
  return { name, metrics, facts: facts(raw['facts_kept'], raw['facts_wanted']) }
}

function checked(value: unknown): Comparison['checked'] {
  const raw = obj(value)
  const items = keep(raw['items'], text)
  return items.length > 0 ? { items, metrics: entries(raw['metrics'], paired) } : undefined
}

function perRight(value: unknown): PerRight {
  const raw = obj(value)
  return {
    n: count(raw['n']),
    dropped: count(raw['dropped']),
    independent: count(raw['independent']),
    reference: num(raw['reference']),
    candidate: num(raw['candidate']),
    change: num(raw['change_pct']),
    interval: range(raw['ci95_pct']),
    verdict: PER_RIGHT_VERDICTS.find((v) => v === raw['verdict']) ?? 'no data',
  }
}

function weighted(value: unknown): Weighted {
  const raw = obj(value)
  return {
    withheld: text(raw['withheld']),
    attempts: num(raw['attempts_pct']),
    price: num(raw['price_pct']),
    time: num(raw['time_pct']),
    change: num(raw['change_pct']),
    interval: range(raw['ci95_pct']),
  }
}

function comparison(value: unknown): Comparison | undefined {
  const raw = obj(value)
  const arm = text(raw['arm'])
  const against = text(raw['against'])
  if (!arm || !against) return undefined
  return {
    arm,
    against,
    thesis: text(raw['thesis']),
    metrics: entries(raw['metrics'], paired),
    facts: facts(raw['facts_kept'], raw['facts_wanted']),
    exitCodesPreserved: num(raw['exit_codes_preserved']),
    state: STATES.find((s) => s === raw['state']),
    outcomes: Object.values(entries(raw['outcomes'], quality)),
    groups: Object.values(entries(raw['groups'], group)),
    checked: checked(raw['checked']),
    perRight: raw['per_right_result'] ? entries(raw['per_right_result'], perRight) : undefined,
    weighted: raw['weighted'] ? weighted(raw['weighted']) : undefined,
  }
}

export const slugOf = (value: string): string =>
  value
    .normalize('NFKD')
    .replace(/[^\w\s-]/g, '')
    .trim()
    .replace(/[\s_]+/g, '-')
    .toLowerCase() || 'item'

function textRefs(value: unknown): TextRef[] | undefined {
  const refs = list(value).flatMap((entry) => {
    const raw = obj(entry)
    const file = text(raw['file'])
    const withheld = text(raw['withheld'])
    return file || withheld
      ? [{ file, withheld, characters: num(raw['characters']), sha256: text(raw['sha256']) }]
      : []
  })
  return refs.length > 0 ? refs : undefined
}

function counted(value: unknown): Counted | undefined {
  const raw = obj(value)
  const wanted = num(raw['wanted'])
  const arms = entries(raw, (entry, key) => (key === 'wanted' ? undefined : num(entry)))
  return wanted === undefined || wanted === 0 ? undefined : { wanted, arms }
}

function factsOf(all: unknown, byKind: unknown): Item['facts'] {
  const total = counted(all)
  const kinds = entries(byKind, counted)
  return total && Object.keys(kinds).length > 0 ? { ...total, kinds } : total
}

function ranOf(runs: unknown): Item['ran'] {
  const priced = obj(obj(obj(runs)['values'])['cost in dollars'])
  const counts = entries(priced, (values) => list(values).filter((value) => num(value) !== undefined).length)
  return Object.keys(counts).length > 0 ? counts : undefined
}

function item(value: unknown): Item | undefined {
  const raw = obj(value)
  const id = text(raw['id'])
  if (!id) return undefined
  return {
    id,
    slug: slugOf(id),
    title: text(raw['title']),
    note: text(raw['note']),
    group: text(raw['group']),
    family: text(raw['family']),
    paired: 'runs' in raw,
    ran: ranOf(raw['runs']),
    exitCodes: entries(raw['exit_codes'], num),
    commands: entries(raw['commands'], text),
    metrics: entries(raw['metrics'], (entry) => entries(entry, num)),
    facts: factsOf(raw['facts'], raw['facts_by_kind']),
    outcomes: entries(raw['outcomes'], (byArm) =>
      entries(byArm, (entry) => {
        const passed = num(obj(entry)['passed'])
        const total = num(obj(entry)['total'])
        return passed === undefined || total === undefined ? undefined : { passed, total }
      }),
    ),
    texts: entries(raw['texts'], textRefs),
  }
}

function metricSpec(value: unknown): MetricSpec | undefined {
  const raw = obj(value)
  const name = text(raw['name'])
  if (!name) return undefined
  return {
    name,
    field: text(raw['field']),
    yesNo: raw['yes_no'] === true || typeof raw['checklist'] === 'string',
    except: Object.keys(obj(raw['except'])).length > 0 ? entries(raw['except'], text) : undefined,
    better: raw['better'] === 'higher' ? 'higher' : 'lower',
  }
}

function overhead(value: unknown): Overhead | undefined {
  const raw = obj(value)
  const name = text(raw['name'])
  const tokens = num(raw['tokens'])
  return name && tokens !== undefined ? { name, per: text(raw['per']) ?? 'session', tokens } : undefined
}

function economics(value: unknown): Economics | undefined {
  const raw = obj(value)
  const arm = text(raw['arm'])
  const against = text(raw['against'])
  if (!arm || !against) return undefined
  return {
    arm,
    against,
    savedPerItem: num(raw['saved_tokens_per_item']),
    sessionOverhead: num(raw['session_overhead_tokens']),
    turnOverhead: num(raw['turn_overhead_tokens']),
    breakEvenTurns: num(raw['break_even_turns']) ?? null,
    netByTurns: Object.entries(obj(raw['net_by_turns']))
      .flatMap(([turns, entry]): [number, number][] => {
        const net = num(entry)
        return net === undefined ? [] : [[Number(turns), net]]
      })
      .toSorted((a, b) => a[0] - b[0]),
  }
}

function claim(value: unknown): Claim | undefined {
  const raw = obj(value)
  const arm = text(raw['arm'])
  const metric = text(raw['metric'])
  const published = num(raw['published'])
  if (!arm || !metric || published === undefined) return undefined
  return {
    arm,
    against: text(raw['against']),
    metric,
    stat: text(raw['stat']),
    published,
    recomputed: num(raw['recomputed']),
    matches: raw['matches'] === true,
    where: text(raw['where']),
  }
}

function input(value: unknown, name: string, publicWith?: string): Input {
  const raw = obj(value)
  const url = text(raw['url'])
  const rest = { name, kind: text(raw['kind']), pin: text(raw['commit']) ?? text(raw['sha256']) }
  return publicWith && url?.includes(`/releases/download/v${publicWith}/`)
    ? { ...rest, unreleased: true }
    : { ...rest, url }
}

const keep = <T>(value: unknown, map: (entry: unknown) => T | undefined): T[] =>
  list(value).flatMap((entry) => {
    const mapped = map(entry)
    return mapped === undefined ? [] : [mapped]
  })

/** A saving is never a clean win when quality was checked on some jobs only and the file does not split them. */
function guarded(comparisons: Comparison[], items: Item[], parts: Part[]): Comparison[] {
  const judged = items.filter((entry) =>
    Object.values(entry.outcomes).some((byArm) => Object.keys(byArm).length > 0),
  ).length
  if (judged === 0 || judged === items.length || parts.length > 0) return comparisons
  return comparisons.map((entry) =>
    entry.state === 'saves-quality-held' ? { ...entry, state: 'saves-quality-not-measured' } : entry,
  )
}

const unsettled = (outcomes: Quality[]): Quality[] =>
  outcomes.map((one) => (one.verdict === 'worse' ? one : { ...one, verdict: 'not proven' }))

/** A first part of a recording proves a saving at most, never that the quality is the same. */
function early(comparisons: Comparison[], provisional: string | undefined): Comparison[] {
  if (!firstPartOf(provisional)) return comparisons
  return comparisons.map((entry) => ({
    ...entry,
    state: entry.state === 'saves-quality-held' ? 'saves-quality-not-proven' : entry.state,
    outcomes: unsettled(entry.outcomes),
  }))
}

/** The sides as declared; without a declaration, the side that is only ever compared against is the baseline. */
function armsOf(declared: Arm[], items: Item[], comparisons: Comparison[]): Arm[] {
  if (declared.length > 0) return declared
  const names = [
    ...new Set(items.flatMap((entry) => Object.values(entry.metrics).flatMap((byArm) => Object.keys(byArm)))),
  ]
  return names.map((name) => ({
    name,
    role: comparisons.some((c) => c.arm === name) ? 'candidate' : 'baseline',
  }))
}

/** Where no tool stands in a test, the sides of ours are what it tests, and no control: Claude Code itself, in its version. */
function withTested(raw: Record<string, unknown>): Record<string, unknown> {
  const arms = list(raw['arms']).map(obj)
  if (arms.some((arm) => roleOf(arm['role']) === 'candidate')) return raw
  const own = new Set(arms.filter((arm) => arm['ours'] === true).map((arm) => arm['name']))
  if (own.size === 0) return raw
  const version = text(obj(raw['harness'])['agent'])?.match(/^Claude Code (\d+(?:\.\d+)+)/)?.[1]
  const tested = (field: string, name: string, more: Record<string, unknown>) =>
    list(raw[field])
      .map(obj)
      .map((one) => (own.has(one[name]) ? Object.assign({}, one, more, { role: 'candidate' }) : one))
  return Object.assign({}, raw, {
    arms: tested('arms', 'name', { tool: { version } }),
    standings: tested('standings', 'arm', {}),
  })
}

export function parseCase(
  value: unknown,
  toolOf: (id: string, declared?: string) => string,
): Case | undefined {
  const raw = withTested(obj(value))
  const id = text(raw['id'])
  if (!id) return undefined
  const items = keep(raw['items'], item)
  const specs = keep(raw['metric_specs'], metricSpec)
  const declared = keep(raw['comparisons'], comparison)
  const standings = keep(raw['standings'], standing)
  const given = keep(raw['parts'], part)
  const parts = given.length > 0 ? given : partsOf(standings, declared, items)
  const settings = harness(raw['harness'])
  const publicWith = text(raw['public_with'])
  const comparisons = early(guarded(declared, items, parts), settings.provisional)
  return {
    id,
    tool: toolOf(id, text(raw['tool'])),
    publicWith,
    title: text(raw['title']) ?? id,
    question: text(raw['question']),
    limits: text(raw['limits']),
    independentItems: text(raw['independent_items']),
    evidence: EVIDENCE.find((e) => e === raw['evidence']) ?? 'unknown',
    metrics:
      specs.length > 0
        ? specs
        : [...new Set(comparisons.flatMap((c) => Object.keys(c.metrics)))].map((name) => ({
            name,
            yesNo: false,
            better: 'lower',
          })),
    inputs: Object.entries(obj(raw['inputs'])).map(([name, entry]) => input(entry, name, publicWith)),
    arms: armsOf(keep(raw['arms'], armOf), items, comparisons),
    order: num(raw['order']) ?? 0,
    fn: text(raw['function']),
    harness: settings,
    exhibits: keep(raw['exhibits'], exhibit),
    pledges: keep(raw['promises'], pledge),
    standings,
    parts,
    comparisons,
    overhead: keep(raw['overhead'], overhead),
    economics: keep(raw['economics'], economics),
    claims: keep(raw['claims'], claim),
    items,
  }
}
