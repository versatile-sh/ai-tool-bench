import { isSlight } from './duel.ts'
import { list, num, obj, text } from './parse.ts'

/** The form of the file with the choices that this site reads; any other one is refused. */
const FORM = 'ai-tool-bench-best/1'

/** What a change is of in a test in which an AI works; in every other test it is of the tokens to read. */
export const COST = 'cost in dollars'

/** What the rule looked at, for a whole choice or for one kind of example inside its test. */
type Numbers = {
  /** The independent examples that the change comes from. */
  examples: number
  /** The change of a typical example in per cent, and where it probably lies. */
  typical?: number
  range?: [low: number, high: number]
  /** How probable it is that luck does this, corrected for all questions that were asked together. */
  luck?: number
  on: boolean
}

/** One kind of example inside a test. One that is off takes its part away from a choice that is on. */
export type Part = Numbers & {
  name: string
  items: number
  /** How many of them got a smaller number with the tool. */
  better: number
}

/** The reason of a tool whose text loses only named things while whole jobs with it cost less and stay as good. */
export const NAMED_LOSS = 'named-loss'

/** The reason of a way of our own for which everything is proven, and whose plan still wants something first. */
export const WAITING = 'ours-waits'

/** What such a way waits for, by its name in the table. */
export type Waits = 'second recording' | 'person'

/** A name that this site does not know is left to a person, so that nothing looks switched on. */
const waitsIn = (value?: string): Waits | undefined =>
  value === undefined || value === 'second recording' ? value : 'person'

/** What such a tool loses, part by part, and what whole jobs with it saved, all of them together. */
export type Named = {
  parts: { kind: string; lost: number; of: number }[]
  /** The test with whole jobs that the saving comes from. */
  test: string
  change: number
  examples: number
}

/** One tool in one test, and whether the rule of the benchmark says to call it. The rule is there and not here. */
export type Choice = Numbers & {
  test: string
  /** What the tool is used for; a test that mixes several jobs has none. */
  job?: string
  side: string
  /** A way without any tool, such as `git status -sb`; then the tool and its version are empty. */
  plain?: string
  tool: string
  version: string
  against: string
  /** What the change is of, by its name in the test; a test without a number has none. */
  metric?: string
  /** The change of all examples together in per cent, as the page of the test says it. */
  total?: number
  reason: string
  /** Set for a side that ran our own program, which then called the tool. */
  ours?: true
  /** What a way of our own waits for before anything turns it on, whatever its numbers are. */
  waits?: Waits
  /** How many whole jobs of the test were right with the tool and without it. */
  right?: { test: string; with: number; without: number; of: number }
  /** The sentence of the benchmark, in English. */
  why: string
  /** For a choice that fails on quality: a loss is proven, or it is not proven that there is none. */
  loss?: 'proven' | 'open'
  /** Set for a named loss: only a person who accepts it may turn the tool on. */
  named?: Named
  behind?: string
  check?: string
  wholeJobs?: string
  confirmedBy?: string
  added?: { median: number; p95: number }
  /** A cost that no number of the test holds, in English. */
  notCounted?: string
  parts: Part[]
}

/** The table of choices as the benchmark wrote it. */
export type Choices = {
  version: string
  from: string
  /** How many questions were asked at once; all of them are corrected together. */
  questions: number
  /** The reasons in the order in which the rule asks; the last one is a proven choice. */
  reasons: string[]
  /** What nobody measured yet, in the English sentences of the benchmark. */
  missing: string[]
  choices: Choice[]
  /** The ways without any tool, judged by the same rule. */
  plain: Choice[]
  /** What was judged for a text that a person pastes, by a recording with that text pasted; no command does that job. */
  pasted: Choice[]
}

function lossIn(why: string): Choice['loss'] {
  if (why.includes('something is lost')) return 'proven'
  return why.includes('not proven that nothing is lost') ? 'open' : undefined
}

function namedIn(raw: Record<string, unknown>): Named | undefined {
  const saving = obj(raw['saving'])
  const [test, change] = [text(saving['test']), num(saving['total_change_pct']) ?? num(saving['change_pct'])]
  const parts = list(obj(raw['loss'])['parts']).flatMap((value) => {
    const part = obj(value)
    const [kind, lost, of] = [text(part['kind']), num(part['lost']), num(part['of'])]
    return kind && lost !== undefined && of !== undefined ? [{ kind, lost, of }] : []
  })
  if (!test || change === undefined || parts.length === 0) return undefined
  return { parts, test, change, examples: num(saving['examples']) ?? 0 }
}

function rightIn(value: unknown): Choice['right'] {
  const raw = obj(value)
  const [test, own, without, of] = [text(raw['test']), num(raw['with']), num(raw['without']), num(raw['of'])]
  return test && own !== undefined && without !== undefined && of
    ? { test, with: own, without, of }
    : undefined
}

function numbersOf(raw: Record<string, unknown>): Numbers {
  const [low, high] = list(raw['ci95_pct']).map(num)
  return {
    examples: num(raw['examples']) ?? 0,
    typical: num(raw['change_pct']),
    range: low === undefined || high === undefined ? undefined : [low, high],
    luck: num(raw['corrected_p']),
    on: raw['state'] === 'on',
  }
}

function partOf(value: unknown): Part[] {
  const raw = obj(value)
  const name = text(raw['name'])
  const [items = 0, better = 0] = [num(raw['items']), num(raw['better'])]
  return name ? [Object.assign(numbersOf(raw), { name, items, better })] : []
}

function choiceOf(value: unknown): Choice[] {
  const raw = obj(value)
  const [test, side, reason] = ['test', 'side', 'reason'].map((name) => text(raw[name]))
  const [tool, plain] = [text(raw['tool']), text(raw['plain'])]
  if (!test || !side || !reason || !(tool || plain)) return []
  const added = obj(raw['added_ms'])
  const [median, p95] = [num(added['median']), num(added['p95'])]
  const why = text(raw['why']) ?? ''
  return [
    {
      ...numbersOf(raw),
      test,
      job: text(raw['function']),
      side,
      plain,
      tool: tool ?? '',
      version: text(raw['tool_version']) ?? '',
      against: text(raw['against']) ?? '',
      metric: text(raw['metric']),
      total: num(raw['total_change_pct']),
      reason,
      ...(raw['ours'] === true && { ours: true as const }),
      waits: waitsIn(text(raw['waits'])),
      right: rightIn(raw['right']),
      why,
      loss: lossIn(why),
      named: reason === NAMED_LOSS ? namedIn(raw) : undefined,
      behind: text(raw['behind']),
      check: text(raw['check']),
      wholeJobs: text(raw['whole_jobs']),
      confirmedBy: text(raw['confirmed_by']),
      added: median === undefined || p95 === undefined ? undefined : { median, p95 },
      notCounted: text(raw['not_counted']),
      parts: list(raw['kinds']).flatMap(partOf),
    },
  ]
}

/** Reads the table. One in another form, with invented numbers or without any choice is no table. */
export function readChoices(value: unknown): Choices | undefined {
  const raw = obj(value)
  const choices = list(raw['choices']).flatMap(choiceOf)
  if (raw['schema'] !== FORM || raw['kind'] !== 'measured' || choices.length === 0) return undefined
  return {
    version: text(raw['version']) ?? '',
    from: text(raw['from']) ?? '',
    questions: num(raw['questions']) ?? 0,
    reasons: list(raw['reasons']).flatMap((reason) => text(reason) ?? []),
    missing: list(raw['missing']).flatMap((sentence) => text(sentence) ?? []),
    choices,
    plain: list(raw['plain']).flatMap(choiceOf),
    pasted: list(raw['pasted']).flatMap(choiceOf),
  }
}

/** Whether the rule asks this about every tool: a named loss is no question, and two are only for ways of our own. */
export const isForEveryTool = (reason: string): boolean =>
  reason !== NAMED_LOSS && !reason.startsWith('ours-')

/** How many questions of the rule a choice answered with yes before the first no; a named loss stopped at loss. */
export const passed = ({ reasons }: Pick<Choices, 'reasons'>, { reason }: Pick<Choice, 'reason'>): number => {
  const questions = reasons.filter((one) => one === reason || isForEveryTool(one))
  return Math.max(0, questions.indexOf(reason === NAMED_LOSS ? 'no-quality' : reason))
}

/** How far a choice came; a named loss stands right below a proven one. */
const rank = ({ reasons }: Choices, { reason }: Choice): number => reasons.indexOf(reason)

/** One job with every choice about it, the one that came furthest first; with a tie the one that saves more. */
export type Job = { id: string; choices: Choice[] }

/** Every job of the table in the order of the file, with its tools or with the ways that need none. */
export function jobsIn(table: Choices, from = table.choices): Job[] {
  const jobs = new Set(from.flatMap(({ job }) => job ?? []))
  return [...jobs].map((id) => ({
    id,
    choices: from
      .filter(({ job }) => job === id)
      .toSorted((a, b) => rank(table, b) - rank(table, a) || (a.typical ?? 0) - (b.typical ?? 0)),
  }))
}

/** What is known about one job: a tool is proven, one needs a yes to a loss, none is proven, what saves is worse, or none saves. */
export type Known = 'proven' | 'named-loss' | 'none-proven' | 'saves-with-loss' | 'nothing-saves'

/** The change of all examples together, in per cent, and whether the choice is on; no change while it is too early to tell. */
type Weighed = {
  change?: number
  on: boolean
  named?: boolean
  /** The work gets worse with it, or nobody can rule that out; such a tool is never the best, however cheap. */
  worse?: boolean
}

const saves = ({ change }: Weighed): boolean => change !== undefined && change < 0 && !isSlight(change)

/** The first one that saves or may still save and does not make the work worse, of tools in the order of how far they came. */
export const closestOf = <One extends Weighed>(tried: One[]): One | undefined =>
  tried.find((one) => !one.worse && (one.change === undefined || saves(one)))

export function knownOf(tried: Weighed[]): Known {
  if (tried.some(({ on }) => on)) return 'proven'
  if (tried.some(({ named }) => named)) return NAMED_LOSS
  if (closestOf(tried)) return 'none-proven'
  return tried.some(saves) ? 'saves-with-loss' : 'nothing-saves'
}
