import { asOftenRight } from './own.ts'
import type { Words } from './status.ts'
import { isSmallLoss, shareLost } from './loss.ts'
import type { Pass, QualityVerdict, Verdict } from './model.ts'
import type { FirstPart } from './first-part.ts'

/** The ten measures of every test, in the order a page shows them; facts kept has two parts, never added. */
export const MEASURE_IDS = [
  'right',
  'factsRead',
  'factsAnswer',
  'wait',
  'total',
  'reasoned',
  'thinkingCalls',
  'requests',
  'toolCalls',
  'read',
  'written',
  'price',
] as const

export type MeasureId = (typeof MEASURE_IDS)[number]

/** What one side took per job or per file: `of` is the whole it counts in, `part` a part of it said beside it. */
export type Taken = { value: number; of?: number; part?: number }

export type Missing = 'no model' | 'busy' | 'not recorded' | 'not applicable'

export type Mark = 'better' | 'worse' | 'same'

/** One measure with both sides, the one without the tool first. `mark` judges the side with the tool. */
export type Filled = {
  id: MeasureId
  sides: [Taken, Taken]
  mark: Mark
  proven: boolean
  held?: boolean
  /** Where the difference of two shares probably lies, in points. */
  points?: [number, number]
  /** It held on fewer than 35 projects, so the answer speaks of these jobs only. */
  onTheseJobs?: boolean
  compared?: Compared
  /** No verdict was asked of this number, so nothing is said about chance. */
  unasked?: boolean
  /** Fewer are right than without the tool, and the check does not hold it. */
  fewer?: boolean
  /** The side is our own and not as often right as the other one, although the check holds it. */
  strict?: boolean
  /** A gain of a side whose work got worse, so it is no gain to show as one. */
  doubt?: boolean
}

/**
 * How the two sides compare item by item: the change of the typical item in per cent with every family counted
 * once, the change of the middle item, and how many of the items came out the same.
 */
export type Compared = {
  verdict?: Verdict
  typical?: number
  interval?: [number, number]
  median?: number
  same?: number
  of?: number
  /** Which way most items went, where the average may not have moved. */
  mostOnly?: 'better' | 'worse'
}

export type Empty = { id: MeasureId; why: Missing }

export type Row = Filled | Empty

export const isFilled = (row: Row): row is Filled => 'sides' in row

/**
 * The parts of the time of one job; together they are its total time. Reasoning and writing are one part,
 * because text that follows reasoning arrives all at once and the two cannot be told apart.
 */
export const PHASES = ['waiting', 'working', 'tools', 'rest'] as const

export type Phase = (typeof PHASES)[number]

/** `reasoning` is not a part: at most that much of the time at work was reasoning. */
export type Stages = Record<Phase, number> & { reasoning?: number }

/** A check that is none of the ten measures, under the name that the result gives it. */
export type Aside = Omit<Filled, 'id'> & { name: string }

/** Rounds whose tools ran beside other work, so their times count nowhere. */
export type BesideWork = { lost: number; of: number }

export type Scorecard = {
  model: boolean
  rows: Row[]
  beside: Aside[]
  stages?: [Stages, Stages]
  besideWork?: BesideWork
}

/** One check that both sides took, the one without the tool first. */
/** A second test on new examples that proved the same saving. */
export type Answered = { examples: number }

export type Checked = {
  sides: [Pass, Pass]
  verdict?: QualityVerdict
  general?: boolean
  alone?: QualityVerdict
  interval?: [number, number]
  /** The test counted it and gives it no verdict. */
  unasked?: boolean
}

/** The names that each check has in the result files. */
export const CHECKS = {
  factsRead: ['information still visible'],
  factsAnswer: ['facts kept'],
  beside: ['safe'],
}

/** The fields of a recording that count facts and wrong statements; a result file names them as it likes. */
export const FIELDS = {
  factsRead: 'facts_read_pct',
  factsAnswer: 'facts_answer_pct',
  mistakes: 'answer_mistakes',
}

/** What a test knows of its two sides: whether the work was right, and the facts in what was read and said. */
export type Measured = {
  model: boolean
  /** Set where the side with the tool is a program or a setting of ours, which has to do more. */
  ours?: boolean
  right?: Checked
  factsRead?: Checked
  factsAnswer?: Checked
  /** The checks that are none of the ten measures. */
  beside?: (Checked & { name: string })[]
  /** At most how long a side reasoned, in ms; a bound, which no verdict uses. */
  atMost?: (side: 0 | 1) => number | undefined
  /** Whether any round of the recording lost its times. */
  busy?: boolean
  besideWork?: BesideWork
  /** Wrong statements in the answer of one job, for both sides. */
  mistakes?: [number, number]
  /** Measures that a recording covers and that say nothing about the tool. */
  absent?: MeasureId[]
  mean: (metric: string, side: 0 | 1) => number | undefined
  compared: (metric: string) => Compared | undefined
}

export const METRICS = {
  total: 'total time in ms',
  modelTime: 'time waiting for the model in ms',
  working: 'time of the model at work in ms',
  thinking: 'time spent thinking in ms',
  writing: 'time writing in ms',
  thinkingCalls: 'reasoning calls',
  requests: 'requests',
  toolCalls: 'tool calls',
  text: 'tokens',
  fresh: 'fresh input tokens',
  cached: 'cached input tokens',
  cacheShare: 'tokens from the cache in percent',
  written: 'output tokens',
  reasoned: 'thinking tokens',
  price: 'cost in dollars',
} as const

/** The metrics of each part, the newest names first; older results cut the model at work in two. */
export const PHASE_METRICS: Record<Phase, string[][]> = {
  waiting: [['time waiting for the first token in ms']],
  working: [[METRICS.working], [METRICS.thinking, METRICS.writing]],
  tools: [['time in tools in ms']],
  rest: [['rest of the time in ms']],
}

type Pair = [number, number]

const SAME = 0.0005

const pairOf = (measured: Measured, metric: string): Pair | undefined => {
  const [without, own] = [measured.mean(metric, 0), measured.mean(metric, 1)]
  return without === undefined || own === undefined ? undefined : [without, own]
}

const markOf = ([without, own]: Pair, higher = false): Mark => {
  if (Math.abs(own - without) <= SAME * Math.max(Math.abs(without), Math.abs(own))) return 'same'
  return own > without === higher ? 'better' : 'worse'
}

const provenBy = (verdict: Verdict | QualityVerdict | undefined, mark: Mark): boolean =>
  mark === 'better'
    ? verdict === 'improves' || verdict === 'better'
    : mark === 'worse' && (verdict === 'worsens' || verdict === 'worse')

const verdictOf = (measured: Measured, metric: string): Verdict | undefined =>
  measured.compared(metric)?.verdict

const missingFor = (measured: Measured, id: MeasureId): Missing => {
  if (measured.absent?.includes(id)) return 'not applicable'
  if (id === 'factsRead') return measured.model ? 'not recorded' : 'not applicable'
  if (!measured.model) return 'no model'
  const lost = id === 'total' && pairOf(measured, METRICS.modelTime)
  return (id === 'total' || id === 'wait') && (measured.busy || lost) ? 'busy' : 'not recorded'
}

type Filler = (
  values: Pair,
  verdict: Verdict | undefined,
  extra?: { of?: Pair | undefined; part?: Pair | undefined },
) => Omit<Filled, 'id'>

const filled: Filler = (values, verdict, { of, part } = {}) => {
  const mark = markOf(values)
  const side = (index: 0 | 1): Taken =>
    Object.assign({ value: values[index] }, of && { of: of[index] }, part && { part: part[index] })
  const unasked = (verdict ?? 'no data') === 'no data'
  return Object.assign(
    { sides: [side(0), side(1)] satisfies Filled['sides'], mark, proven: provenBy(verdict, mark) },
    unasked && { unasked },
  )
}

const simple = (measured: Measured, metric: string): Omit<Filled, 'id'> | undefined => {
  const values = pairOf(measured, metric)
  return (
    values &&
    Object.assign(filled(values, verdictOf(measured, metric)), { compared: measured.compared(metric) })
  )
}

const passed = ({ passed: count, total, pct, totalOnly }: Pass): Taken =>
  totalOnly ? { value: pct } : { value: count, of: total }

const holds = (verdict: QualityVerdict | undefined): boolean => verdict === 'held' || verdict === 'better'

function checkedOf(check: Checked | undefined, ours = false): Omit<Filled, 'id'> | undefined {
  if (!check) return undefined
  const [without, own] = check.sides
  const mark = markOf([without.pct, own.pct], true)
  const { verdict, alone = verdict, interval } = check
  return {
    sides: [passed(without), passed(own)],
    mark,
    proven: provenBy(verdict, mark),
    held: holds(verdict),
    ...(interval && { points: interval }),
    ...(mark === 'worse' && !holds(alone) && { fewer: true }),
    ...(ours && holds(alone) && !asOftenRight(without, own) && { strict: true }),
    ...(check.general === false && { onTheseJobs: true }),
    ...(check.unasked && { unasked: true }),
  }
}

function readOf(measured: Measured): Omit<Filled, 'id'> | undefined {
  const text = simple(measured, METRICS.text)
  if (text && !measured.model) return text
  const fresh = pairOf(measured, METRICS.fresh)
  const cached = pairOf(measured, METRICS.cached)
  if (!fresh || !cached) return text
  const all: Pair = [fresh[0] + cached[0], fresh[1] + cached[1]]
  const share =
    pairOf(measured, METRICS.cacheShare) ??
    ([(100 * cached[0]) / (all[0] || 1), (100 * cached[1]) / (all[1] || 1)] satisfies Pair)
  const [first, second] = [verdictOf(measured, METRICS.fresh), verdictOf(measured, METRICS.cached)]
  return filled(all, first === second ? first : undefined, { part: share })
}

function answeredOf(measured: Measured): Omit<Filled, 'id'> | undefined {
  const facts = checkedOf(measured.factsAnswer)
  const wrong = measured.mistakes
  if (facts && wrong) facts.sides.forEach((side, index) => (side.part = wrong[index]))
  return facts
}

const takenOf: Record<MeasureId, (measured: Measured) => Omit<Filled, 'id'> | undefined> = {
  right: (measured) => checkedOf(measured.right, measured.ours),
  factsRead: (measured) => checkedOf(measured.factsRead),
  factsAnswer: answeredOf,
  wait: (measured) => simple(measured, METRICS.modelTime),
  total: (measured) => simple(measured, METRICS.total),
  reasoned: (measured) => simple(measured, METRICS.reasoned),
  thinkingCalls: (measured) => {
    const values = pairOf(measured, METRICS.thinkingCalls)
    return (
      values &&
      filled(values, verdictOf(measured, METRICS.thinkingCalls), { of: pairOf(measured, METRICS.requests) })
    )
  },
  requests: (measured) => simple(measured, METRICS.requests),
  toolCalls: (measured) => simple(measured, METRICS.toolCalls),
  read: readOf,
  written: (measured) => simple(measured, METRICS.written),
  price: (measured) => simple(measured, METRICS.price),
}

function stagesOf(measured: Measured): [Stages, Stages] | undefined {
  const sources = (phase: Phase): string[] =>
    PHASE_METRICS[phase].find((metrics) => metrics.every((metric) => pairOf(measured, metric))) ?? []
  if (PHASES.some((phase) => phase !== 'rest' && sources(phase).length === 0)) return undefined
  const side = (index: 0 | 1): Stages => {
    const at = (phase: Phase): number =>
      sources(phase).reduce((sum, metric) => sum + (measured.mean(metric, index) ?? 0), 0)
    const reasoning = measured.atMost?.(index) ?? measured.mean(METRICS.thinking, index)
    return Object.assign(
      { waiting: at('waiting'), working: at('working'), tools: at('tools'), rest: at('rest') },
      reasoning !== undefined && { reasoning },
    )
  }
  return [side(0), side(1)]
}

/** The ten measures of a test, each with both sides or with the reason why it has none. */
export function scorecard(measured: Measured): Scorecard {
  const rows = MEASURE_IDS.map((id): Row => {
    const taken = takenOf[id](measured)
    return taken ? Object.assign({ id }, taken) : { id, why: missingFor(measured, id) }
  })
  const beside = (measured.beside ?? []).flatMap((check) => {
    const taken = checkedOf(check)
    return taken ? [{ name: check.name, ...taken }] : []
  })
  const { besideWork } = measured
  return {
    besideWork,
    model: measured.model,
    rows,
    beside,
    stages: measured.model ? stagesOf(measured) : undefined,
  }
}

/** Measures without a number that stand together and share one reason, or one measure with its numbers. */
export type Stretch = Filled | { ids: MeasureId[]; why: Missing }

export function stretches(rows: Row[]): Stretch[] {
  const out: Stretch[] = []
  for (const row of rows) {
    const last = out.at(-1)
    if (isFilled(row)) out.push(row)
    else if (last && 'ids' in last && last.why === row.why) last.ids.push(row.id)
    else out.push({ ids: [row.id], why: row.why })
  }
  return out
}

/**
 * Where the two numbers on the screen and the item by item comparison disagree: they point in different
 * directions, or the numbers say it saves and the verdict does not.
 */
export type Conflict = 'direction' | 'verdict'

/** A way without the tool that saves about as much (`not proven` better) or more than it does. */
export type Simpler = { name: { en: string; 'pt-br': string }; more: boolean }

/** What a test answers: the change of its main number in per cent, below zero when the tool saves. Its colour is `toneOf`. */
export type Answer = {
  main: 'read' | 'price'
  /** What a reader has to know beside the number: why it costs more, or that Claude hardly used the tool. */
  because?: Words
  /** What the count of right answers leaves out, where all that stands in it is right. */
  leftOut?: Words
  change: number
  proven: boolean
  /** Too few independent examples for any word about the difference. */
  few?: boolean
  /** Only texts were compared, and the tool never did a whole job with an AI in any test. */
  textOnly?: boolean
  /** How far the recording is, where the answer rests on a first part. */
  early?: FirstPart
  /** A first part of a recording proves the saving and not yet that the work stays as good. */
  waiting?: boolean
  /** The side with the tool failed more jobs. */
  failed: boolean
  /** The side with the tool failed more jobs or kept fewer facts. */
  lost: boolean
  /** The work got worse, whatever the price: more jobs fail, or more than a small part of the facts is lost. */
  spoiled?: boolean
  /** Fewer jobs came out right, and the check does not hold it: a saving is no gain then. */
  fewer?: boolean
  /** Our own way was not as often right as no tool, although the check holds it: for ours that is not enough. */
  strict?: boolean
  /** The share of the facts that the side with the tool lost, when it lost any. */
  loss?: number
  /** The quality is not held: something is lost, or the check proves nothing yet. */
  doubt?: boolean
  /** The saving could still be luck once all questions of the table of choices count together. */
  luck?: { p: number; questions: number; answered?: Answered }
  conflict?: Conflict
  /** The simpler option that does as well or better, when there is one. */
  simpler?: Simpler
  typical?: number
  /** Where the typical change probably lies. */
  interval?: [number, number]
  median?: number
  /** Items that came out the same, said when they are many. */
  unchanged?: { count: number; of: number }
  /** Quality held on fewer than 35 projects, so it is said of these jobs only. */
  onTheseJobs?: boolean
  /** Which way most items went, where the average may not have moved. */
  mostOnly?: { way: 'better' | 'worse'; unchanged: number }
}

/** From this share of items on, a page says how many the tool left as they were. */
export const MANY = 0.2

const FLAT = 0.05

export function conflictOf(change: number, compared: Compared | undefined): Conflict | undefined {
  const saves = change < -FLAT
  const { typical, verdict } = compared ?? {}
  if (typical !== undefined && Math.abs(typical) >= FLAT && Math.abs(change) >= FLAT && typical < 0 !== saves)
    return 'direction'
  if (verdict === undefined || Math.abs(change) < FLAT) return undefined
  return saves !== (verdict === 'improves') && (saves || verdict === 'improves') ? 'verdict' : undefined
}

type Kept = {
  failed: boolean
  lost: boolean
  loss: number
  spoiled: boolean
  fewer: boolean
  strict: boolean
  doubt: boolean
}

/** What the side with the tool keeps of the quality; a first part of whole jobs is too early to say that it held. */
function keptIn({ model, rows }: Scorecard, first?: FirstPart): Kept {
  const of = (id: MeasureId): Filled | undefined => rows.filter(isFilled).find((row) => row.id === id)
  const worse = (id: MeasureId): boolean => {
    const check = of(id)
    return check?.mark === 'worse' && (!model || check.proven)
  }
  const shareOf = (id: MeasureId): number => {
    const facts = of(id)
    return facts && worse(id) ? shareLost(...facts.sides) : 0
  }
  const failed = worse('right')
  const lost = failed || worse('factsRead') || worse('factsAnswer')
  const loss = Math.max(shareOf('factsRead'), shareOf('factsAnswer'))
  const strict = model && of('right')?.strict === true
  const doubt = lost || strict || (model && (first !== undefined || of('right')?.held !== true))
  const fewer = model && of('right')?.fewer === true
  return { failed, lost, loss, spoiled: failed || !isSmallLoss(loss), fewer, strict, doubt }
}

const QUALITY = new Set<MeasureId>(['right', 'factsRead', 'factsAnswer'])

/** The measures of a test, where a gain says so when the work beside it got worse. */
export function withDoubt(card: Scorecard): Scorecard {
  const { spoiled, fewer, strict } = keptIn(card)
  if (!spoiled && !fewer && !strict) return card
  const rows = card.rows.map((row) =>
    isFilled(row) && row.mark === 'better' && !QUALITY.has(row.id) ? { ...row, doubt: true } : row,
  )
  return { ...card, rows }
}

/** The answer of a test against the same work without the tool: price of a job, or size of a text. */
export function answerOf(card: Scorecard, simpler?: Simpler, first?: FirstPart): Answer | undefined {
  const { model, rows } = card
  const filledRows = rows.filter(isFilled)
  const main = model ? 'price' : 'read'
  const row = filledRows.find((candidate) => candidate.id === main)
  const of = (id: MeasureId): Filled | undefined => filledRows.find((candidate) => candidate.id === id)
  if (!row || !row.sides[0].value) return undefined
  const change = 100 * (row.sides[1].value / row.sides[0].value - 1)
  const conflict = conflictOf(change, row.compared)
  const proven = row.proven && !conflict
  const { failed, lost, loss, spoiled, fewer, strict, doubt } = keptIn(card, first)
  const waiting = first !== undefined && model && proven && change < 0 && !lost && !fewer
  const { typical, interval, median, same, of: items, mostOnly } = row.compared ?? {}
  const onTheseJobs = model && of('right')?.onTheseJobs === true
  return Object.assign(
    { main, change, proven, failed, lost } satisfies Answer,
    row.compared?.verdict === 'too few to tell' && { few: true },
    first && { early: first },
    waiting && { waiting },
    loss > 0 && { loss },
    spoiled && { spoiled },
    fewer && { fewer },
    strict && { strict },
    doubt && { doubt },
    conflict && { conflict },
    simpler && change < 0 && { simpler },
    typical !== undefined && { typical },
    interval && { interval },
    median !== undefined && { median },
    onTheseJobs && { onTheseJobs },
    mostOnly && !proven && { mostOnly: { way: mostOnly, unchanged: same ?? 0 } },
    same !== undefined &&
      items !== undefined &&
      items > 0 &&
      same / items >= MANY && { unchanged: { count: same, of: items } },
  )
}
