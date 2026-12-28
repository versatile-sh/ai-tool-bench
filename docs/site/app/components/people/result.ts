import type { FirstPart } from '../../../src/data/first-part.ts'
import type { Comparison, Pass, Verdict } from '../../../src/data/model.ts'
import type { Tone } from '../../../src/data/tone.ts'

/** The three sides of a test of a skill, in the order in which they are read. */
export const SIDES = ['alone', 'sentence', 'skill'] as const

export type SideId = (typeof SIDES)[number]

export type OfSides<T> = Record<SideId, T>

/** What a side showed against Claude alone; `caught` is a gain whose texts are wrong more often. */
export type Finding = 'better' | 'worse' | 'same' | 'caught' | 'open'

export const TONES: Record<Finding, Tone> = {
  better: 'good',
  worse: 'bad',
  same: 'even',
  caught: 'bad',
  open: 'even',
}

/** The jobs that a page promised to ask for before the first session, where that is more than the engine asks. */
export type Promise = { wins: number; of: number }

const SAYS: Partial<Record<Verdict, Finding>> = { improves: 'better', worsens: 'worse', 'no change': 'same' }

/** True when the engine calls a gain proven and the promise of the page does not. A loss needs no promise. */
export function brokenPromise(pair: Comparison, metric: string, promise?: Promise): boolean {
  const found = pair.metrics[metric]
  return promise !== undefined && found?.verdict === 'improves' && (found.better ?? 0) < promise.wins
}

/** What the measure that decides and the right answers say together. */
export function findingOf(pair: Comparison, metric: string, promise?: Promise): Finding {
  const verdict = pair.metrics[metric]?.verdict
  const said = brokenPromise(pair, metric, promise) ? 'open' : ((verdict && SAYS[verdict]) ?? 'open')
  if (!pair.outcomes.some((outcome) => outcome.verdict === 'worse')) return said
  return said === 'better' ? 'caught' : 'worse'
}

/** Stands for every check that has no words of its own. */
export const OTHER = 'other'

export type MeasureKind = 'share' | 'price' | 'time' | 'tokens' | 'count'

/** One measure of the three sides. A side has a tone only where its difference is more than chance. */
export type Measure = {
  metric: string
  kind: MeasureKind
  better: 'lower' | 'higher'
  decides?: true
  values: OfSides<number>
  tones: Partial<OfSides<Tone>>
  /** The change of a typical job against Claude alone, in percent; without it the averages are compared. */
  typical?: Partial<OfSides<number>>
  /** Where that change probably lies; none where there are too few jobs for a range. */
  ranges?: Partial<OfSides<[number, number]>>
}

/** A difference as a reader compares it: in points for a share, in percent for everything else. */
export function changeOf(
  { kind, values, typical }: Pick<Measure, 'kind' | 'values' | 'typical'>,
  side: SideId,
): number | undefined {
  const [before, after] = [values.alone, values[side]]
  if (kind === 'share') return after - before
  if (typical?.[side] !== undefined) return typical[side]
  return percentOf(before, after)
}

export type Amount = { right: number; of: number }

/** What was counted in all sessions of each side, under the name that the recording gives it. */
export type Total = { count: string; sides: OfSides<Amount>; tones: Partial<OfSides<Tone>> }

/** True when the plain sentence did at least as well as the skill, so that a reader can take it instead. */
export function offered({ sentence, versus }: Result['findings'], main: Measure): boolean {
  if (sentence === 'worse' || sentence === 'caught') return false
  if (versus !== 'open') return versus === 'worse' || versus === 'same'
  const gap = main.values.sentence - main.values.skill
  return main.better === 'higher' ? gap >= 0 : gap <= 0
}

/** True when every side got every job right, so that the jobs were too easy to tell the sides apart. */
export const allRight = ({ findings, right }: Pick<Result, 'findings' | 'right'>): boolean =>
  findings.skill === 'same' &&
  right !== undefined &&
  SIDES.every((side) => right.sides[side].total > 0 && right.sides[side].passed === right.sides[side].total)

/** One job of the test: what it asked, and what each side made of it. */
export type Job = {
  id: string
  asked?: { short: string; all: string[] }
  counts: Partial<OfSides<Amount>>
  /** The share that decides, as the result has it. */
  values: OfSides<number>
  passed: Partial<OfSides<Pick<Pass, 'passed' | 'total'>>>
  /** How much more, in percent, the skill cost and took than Claude alone. */
  price?: number
  time?: number
  /** What went wrong more often with the skill than with Claude alone. */
  failures: Failure[]
}

/** One thing that went wrong: in how many tries of each side, and in which job the most. */
export type Failure = { check: string; skill: number; alone: number; of: number; worst: string }

type Tried = { job: string; side: SideId; failed: string[] }

/** What the skill got wrong more often than Claude alone. A check without words of its own counts as `OTHER`. */
export function failuresIn(sessions: Tried[], known: (check: string) => boolean): Failure[] {
  const named = sessions.map(({ job, side, failed }) => ({
    job,
    side,
    failed: new Set(failed.map((check) => (known(check) ? check : OTHER))),
  }))
  return [...new Set(named.flatMap(({ failed }) => [...failed]))].flatMap((check) => {
    const wrong = named.filter(({ failed }) => failed.has(check))
    const by = (side: SideId, job?: string) =>
      wrong.filter((one) => one.side === side && (job === undefined || one.job === job)).length
    const [skill, alone] = [by('skill'), by('alone')]
    if (skill <= alone) return []
    const more = (job: string) => by('skill', job) - by('alone', job)
    const [worst = ''] = [...new Set(wrong.map(({ job }) => job))].toSorted((a, b) => more(b) - more(a))
    return [{ check, skill, alone, of: named.filter(({ side }) => side === 'skill').length, worst }]
  })
}

/** The second value against the first, in percent. */
export const percentOf = (before = 0, after?: number): number | undefined =>
  before && after !== undefined ? 100 * (after / before - 1) : undefined

const share = (one: { passed: number; total: number } | undefined): number =>
  one?.total ? one.passed / one.total : 1

/** How many right tries a side has fewer than Claude alone, as a share of its tries. */
export const missedIn = ({ passed }: Job, side: SideId): number =>
  Math.max(0, share(passed.alone) - share(passed[side]))

/** The colour of one side of a job against Claude alone; a gain with fewer right tries has none. */
export function toneIn(job: Job, side: SideId, better: Measure['better']): 'good' | 'bad' | undefined {
  const gap = job.values[side] - job.values.alone
  if (side === 'alone' || Math.abs(gap) < 0.05) return undefined
  if (gap < 0 !== (better === 'lower')) return 'bad'
  return missedIn(job, side) > 0 ? undefined : 'good'
}

/** What one side made of a job against Claude alone; `slight` is less than one thing of an average try. */
export type Outcome = { is: 'better' | 'worse' | 'same'; slight: boolean }

export function outcomeOf(job: Job, better: Measure['better'], side: SideId = 'skill'): Outcome {
  const { alone, [side]: own } = job.counts
  const tone = toneIn(job, side, better)
  if (missedIn(job, side) > 0) return { is: 'worse', slight: false }
  if (!tone || (alone && own && alone.right === own.right)) return { is: 'same', slight: false }
  const slight = alone !== undefined && own !== undefined && Math.abs(alone.right - own.right) < 1
  return { is: tone === 'good' ? 'better' : 'worse', slight }
}

/** The example that the plan named before the recording first, then the jobs in which the skill changed the most. */
export function ordered(jobs: Job[], example?: string): Job[] {
  const weight = (job: Job): number =>
    job.id === example
      ? Infinity
      : 1000 * missedIn(job, 'skill') + Math.abs(job.values.skill - job.values.alone)
  return jobs.toSorted((a, b) => {
    const [first, second] = [weight(a), weight(b)]
    return first === second ? 0 : second - first
  })
}

/** Everything that the page of a tested skill shows, apart from the texts themselves. */
export type Result = {
  id: string
  first?: FirstPart
  promise?: Promise
  /** In how many jobs the skill was better and worse than Claude alone, in the measure that decides. */
  wins: number
  losses: number
  /** The plain sentence and the skill against Claude alone, and the skill against the plain sentence. */
  findings: Record<'sentence' | 'skill' | 'versus', Finding>
  failures: Failure[]
  measures: Measure[]
  /** The measure that decides, and what has to stay as it was. */
  totals?: { main: Total; kept?: Total }
  right?: { sides: OfSides<Pick<Pass, 'passed' | 'total'>>; tones: Partial<OfSides<Tone>> }
  loaded?: { used: number; of: number }
  sessions: number
  model?: string
  jobs: Job[]
  example?: string
  limits?: string
  links: { record: string; test: string }
}
