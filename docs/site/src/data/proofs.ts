import { isSlight } from './duel.ts'
import type { MeasureId } from './scorecard.ts'

/** How many of the tries of one job passed its check. */
export type Passed = { passed: number; total: number }

/** One example of a test, both sides beside each other; the one without the tool comes first. */
export type Proof = {
  id: string
  /** The page that holds both whole outputs. */
  href?: string
  /** Where a few lines of both outputs are read when the row opens. */
  pair?: string
  /** The command or file the example is, or the name of the job. */
  job: string
  /** What the job asks for, where `job` then names only the library it is about. */
  asks?: string
  value: [number, number]
  change: number
  /** Facts still there on each side, of `wanted`. */
  kept?: [number, number]
  wanted?: number
  /** What only the side with the tool misses: the kind, how many, of how many. */
  lost?: [kind: string, lost: number, wanted: number][]
  /** The check of the job on both sides, when a model did it. */
  right?: [without: Passed, own: Passed]
  /** The measures of a job on both sides: the columns of its row, and what more its open row shows. */
  measures?: { id: MeasureId; value: [number, number] }[]
  /** The rounds of the job whose time was left out, of how many. */
  untimed?: { lost: number; of: number }
  /** How a person asked for the job: the shortest way on one line, and every way word for word. */
  asked?: { short: string; all: string[] }
}

/** The wordings of a job as its row shows them: the shortest without its line breaks, and all of them. */
export function askedIn(texts: string[]): Proof['asked'] {
  const all = texts.map((text) => text.trim()).filter(Boolean)
  const [short] = all.map((text) => text.replace(/\s+/g, ' ')).toSorted((a, b) => a.length - b.length)
  return short === undefined ? undefined : { short, all }
}

/** A head of the table of examples that its rows can be sorted by. */
export type Column =
  | 'name'
  | 'price'
  | 'right'
  | 'wait'
  | 'total'
  | 'reasoned'
  | 'requests'
  | 'without'
  | 'with'
  | 'change'
  | 'lost'

/** The head a list is sorted by, and whether it was turned round so that the worst comes first. */
export type Sort = { by: Column; back: boolean }

const BACK = '-back'

export const sortWord = ({ by, back }: Sort): string => (back ? `${by}${BACK}` : by)

/** The order an address asks for, where it names a head of this table; else the one the list opens in. */
export function sortOf(asked: string | null, heads: Column[], first: Sort): Sort {
  const back = asked?.endsWith(BACK) ?? false
  const by = heads.find((head) => head === (back ? asked?.slice(0, -BACK.length) : asked))
  return by ? { by, back } : first
}

/** Whether the values under the sorting head grow downwards, as a screen reader is told. */
export const rises = ({ by, back }: Sort): boolean => (by === 'right') === back

const share = ({ passed, total }: Passed): number => (total ? passed / total : 0)

/** The share of an example that only the side with the tool misses: of its facts, or of its right tries. */
export const lostIn = ({ kept, wanted, right }: Proof): number =>
  Math.max(
    0,
    kept && wanted ? (kept[0] - kept[1]) / wanted : 0,
    right ? share(right[0]) - share(right[1]) : 0,
  )

/** An example that came out the same: no size change to speak of, nothing lost and no other result. */
export const unchanged = (proof: Proof): boolean =>
  isSlight(proof.change) &&
  lostIn(proof) === 0 &&
  (!proof.right || share(proof.right[0]) === share(proof.right[1]))

/** A list opens with its biggest saving, or with its worst loss where it says what was lost and loses something. */
export function firstSort(proofs: Proof[], heads: Column[]): Sort {
  if (heads.includes('price')) return { by: 'price', back: false }
  if (heads.includes('lost') && proofs.some((proof) => lostIn(proof) > 0)) return { by: 'lost', back: true }
  return { by: 'change', back: false }
}

const ratio = ([without, own]: [number, number]): number => (without ? own / without - 1 : own)

/** Where an example stands under one head: the lower, the better; undefined where it was not measured. */
function rankOf(proof: Proof, by: Exclude<Column, 'name'>): number | undefined {
  if (by === 'price' || by === 'change') return proof.change
  if (by === 'without') return proof.value[0]
  if (by === 'with') return proof.value[1]
  if (by === 'lost') return lostIn(proof)
  if (by === 'right') return proof.right && proof.right[0].passed - proof.right[1].passed
  const values = proof.measures?.find(({ id }) => id === by)?.value
  return values && (by === 'requests' ? values[1] - values[0] : ratio(values))
}

/** The examples under one head, the best first; one that was not measured there stays last either way. */
export function sorted<One extends Proof>(
  proofs: One[],
  { by, back }: Sort,
  named: (proof: One) => string,
): One[] {
  const turn = back ? -1 : 1
  return proofs.toSorted((a, b) => {
    if (by === 'name') return turn * named(a).localeCompare(named(b), 'en')
    const [one, other] = [rankOf(a, by), rankOf(b, by)]
    if (one === undefined || other === undefined)
      return Number(one === undefined) - Number(other === undefined)
    return turn * (one - other || a.change - b.change)
  })
}

/** The smallest and the biggest move, in whole percent, of examples that went both up and down. */
export function spreadOf(proofs: Proof[]): [least: number, most: number] | undefined {
  const moves = proofs.map(({ change }) => change).filter((change) => !isSlight(change))
  if (!moves.some((move) => move > 0) || !moves.some((move) => move < 0)) return undefined
  const sizes = moves.map(Math.abs)
  return [Math.round(Math.min(...sizes)), Math.round(Math.max(...sizes))]
}

const PREPARATION = /^(?:cd|export|mkdir|cp|git reset)\b/
const PROGRAM = /\$INPUT_[A-Z]+(?:\/[\w.@-]+)*\/([\w.@-]+)/g
const HASH = /\b([0-9a-f]{7})[0-9a-f]{5,}\b/g
const REPORT = /\bREPORT=\S*\/(?:pytest_)?([\w.-]+?)(?:_raw)?\.\w+(?=\s|$)/
const FOLDER = /^cd (?:\/inputs\/)?(\S+)$/

/** What tells one prepared run from another: the report it replays, or the folder it starts in. */
function contextOf(preparation: string[]): string | undefined {
  const report = preparation.map((step) => REPORT.exec(step)?.[1]).find(Boolean)
  if (report) return report.replaceAll('_', ' ')
  return preparation.map((step) => FOLDER.exec(step)?.[1]).find(Boolean)
}

/**
 * A recorded command as a person knows it: without the steps that prepared the recording and the full
 * hashes. `context` names what the preparation chose.
 */
export function typed(recorded: string): { command: string; context?: string } {
  const steps = recorded.split(' && ')
  const start = steps.findIndex((step) => !PREPARATION.test(step))
  const from = Math.max(0, start)
  const command = steps.slice(from).join(' && ').replace(PROGRAM, '$1').replace(HASH, '$1')
  const context = contextOf(steps.slice(0, from))
  return context ? { command, context } : { command }
}

export type Label = { job: string; command: boolean }

/** A job named `fix-library` in the group `fix` is told as what it asks and the library. */
export function jobName(id: string, group: string | undefined, shared = ''): Pick<Proof, 'job' | 'asks'> {
  if (group && id.startsWith(`${group}-`)) return { job: id.slice(group.length + 1), asks: group }
  return { job: id.startsWith(shared) ? id.slice(shared.length) : id }
}

/** What every id of a test starts with, up to a dash, which a reader does not need to see. */
export function sharedPrefix(ids: string[]): string {
  const [first = '', ...rest] = ids
  if (rest.length === 0) return ''
  let prefix = first.slice(0, first.lastIndexOf('-') + 1)
  while (prefix && !rest.every((id) => id.startsWith(prefix) && id.length > prefix.length))
    prefix = prefix.slice(0, prefix.lastIndexOf('-', prefix.length - 2) + 1)
  return prefix
}

/**
 * What each row calls itself. A command says what it ran on only when it repeats; when every row ran the
 * same one, rows are told apart by what it ran on, and the command is said once, in `each`.
 */
export function labelled(recorded: (string | undefined)[]): { rows: (Label | undefined)[]; each?: string } {
  const all = recorded.map((one) => (one ? typed(one) : undefined))
  const times = new Map<string, number>()
  for (const one of all) if (one) times.set(one.command, (times.get(one.command) ?? 0) + 1)
  const [first] = times.keys()
  if (first !== undefined && times.size === 1 && all.length > 1 && all.every((one) => one?.context)) {
    return { rows: all.map((one) => ({ job: one?.context ?? '', command: false })), each: first }
  }
  const rows = all.map((one) => {
    if (!one) return undefined
    const repeats = (times.get(one.command) ?? 0) > 1 && one.context !== undefined
    return { job: repeats ? `${one.command}  # ${one.context}` : one.command, command: true }
  })
  return { rows }
}
