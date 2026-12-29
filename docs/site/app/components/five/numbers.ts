import { isSlight } from '../../../src/data/duel.ts'
import { isSmallLoss, shareLost } from '../../../src/data/loss.ts'
import { isFilled, type Answer, type Filled, type Row, type Taken } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { leanOf } from '../../../src/data/situation.ts'
import { toneOf } from '../../../src/data/tone.ts'
import { headlineOf } from '../score/words.ts'

/** What the strip of a whole job shows, in the order of the page. */
export const OF_JOBS = ['price', 'wait', 'reasoned', 'read', 'written', 'right'] as const

/** What the strip of a text shows: there is no AI, so its length and the facts in it are all there is. */
export const OF_TEXTS = ['read', 'factsRead'] as const

export type FiveId = (typeof OF_JOBS)[number] | (typeof OF_TEXTS)[number]

/**
 * `better` and `worse` are proven. `held` is work that is proven to stay as good, `slight` a proven change that is no
 * difference, `doubt` a gain that does not count because the work beside it may have got worse.
 */
export type State = 'better' | 'worse' | 'held' | 'slight' | 'doubt' | 'open' | 'missing'

export type Cell = {
  id: FiveId
  state: State
  sides?: [without: Taken, own: Taken]
  /** In per cent, or in answers and facts where both sides had the same number of them. */
  change?: number
  /** The change of the averages, on a page whose other changes are the ones of a typical job. */
  averaged?: true
  /** The change of a typical job, written with one digit as the rest of its page has it. */
  typical?: true
  /** The main number of a test that proves nothing, where its range lies almost wholly on one side. */
  leans?: true
} & Pick<Filled, 'points' | 'compared' | 'unasked'>

/** Who is better: a side with proven fewer right answers never is, whatever it costs. */
export type Verdict = 'with' | 'without' | 'lossy' | 'open'

export type Five = {
  cells: Cell[]
  verdict: Verdict
  /** The yes has a catch, which the answer of the test names. */
  caught?: boolean
  /** What the answer of the test is called everywhere, where these numbers speak for no side. */
  label?: Words
  /** A way that people already have and that the tool is not proven to beat. */
  rival?: Words
  /** What a job is called, in the plural. */
  many?: Words
  /** What the test of a skill counts, where that is not the right answers. */
  right?: Words
  /** The jobs with everything right, where the strip counts something finer. */
  whole?: [without: Taken, own: Taken]
  /** The changes are the ones of a typical job, while the sides show averages. */
  typical?: true
}

export type Asked = {
  answer?: Answer
  /** What a tool or a skill is for, where that is none of the numbers here and has a verdict of its own. */
  purpose?: 'better' | 'worse' | 'open'
  /** What the test of a skill counts in place of the right answers. */
  counted?: { name: Words; state: State; sides: [without: Taken, own: Taken] }
  /** The change of a typical job in per cent, where the page shows that one everywhere. */
  typical?: Partial<Record<FiveId, number>>
} & Pick<Five, 'rival' | 'many' | 'right'>

const KEEPS = new Set<FiveId>(['right', 'factsRead'])

const changeOf = (id: FiveId, [without, own]: [Taken, Taken]): number | undefined => {
  if (KEEPS.has(id) && without.of === own.of) return own.value - without.value
  const [before, after] = [without, own].map(({ value, of }) => value / (of ?? 1))
  return before && after !== undefined ? 100 * (after / before - 1) : undefined
}

function cellOf(id: FiveId, row: Row | undefined, { answer, typical, counted }: Asked): Cell {
  if (counted && id === 'right')
    return { id, state: counted.state, sides: counted.sides, change: changeOf(id, counted.sides) }
  if (!row || !isFilled(row)) return { id, state: 'missing' }
  const { sides, mark, held, doubt, points, compared, unasked } = row
  const change = typical?.[id] ?? changeOf(id, sides)
  const main = id === (answer?.main ?? 'price')
  const proven = main && answer ? answer.proven : row.proven
  const state = (): State => {
    if (KEEPS.has(id)) {
      if (proven && mark === 'worse' && id === 'factsRead' && isSmallLoss(shareLost(...sides)))
        return 'slight'
      return proven && mark !== 'same' ? mark : held || (mark === 'same' && !unasked) ? 'held' : 'open'
    }
    if (!proven || mark === 'same') return 'open'
    if (change === undefined || isSlight(change)) return 'slight'
    return mark === 'better' && doubt ? 'doubt' : mark
  }
  const averaged = typical !== undefined && !KEEPS.has(id) && typical[id] === undefined
  return {
    id,
    state: state(),
    sides,
    change,
    ...(main && answer && leanOf(answer) && { leans: true as const }),
    ...(points && { points }),
    ...(compared && { compared }),
    ...(unasked && { unasked }),
    ...(averaged && { averaged }),
    ...(typical?.[id] !== undefined && { typical: true as const }),
  }
}

function verdictOf(cells: Cell[], { answer, purpose, rival }: Asked): Verdict {
  const is = (state: State) => (cell: Cell) => cell.state === state
  const work = cells.find(({ id }) => KEEPS.has(id))
  if (work?.state === 'worse' || purpose === 'worse') return 'without'
  if (purpose === 'open') return 'open'
  if (work?.state === 'better' || purpose === 'better') return rival ? 'open' : 'with'
  const { tone, lossy } = toneOf(answer)
  if (tone === 'bad') return 'without'
  if (tone === 'good') return rival ? 'open' : 'with'
  if (lossy) return 'lossy'
  return cells.some(is('worse')) && !cells.some(is('better')) ? 'without' : 'open'
}

/** The numbers of a test side by side with nothing installed, and which side they speak for. */
export function fiveOf(rows: Row[], model: boolean, asked: Asked = {}): Five {
  const { answer, purpose, rival, many, counted, typical, right = counted?.name } = asked
  const whole = counted && rows.filter(isFilled).find(({ id }) => id === 'right')?.sides
  const cells = (model ? OF_JOBS : OF_TEXTS).map((id) =>
    cellOf(
      id,
      rows.find((row) => row.id === id),
      asked,
    ),
  )
  const verdict = verdictOf(cells, asked)
  return {
    cells,
    verdict,
    ...(verdict === 'with' && toneOf(answer).catch && { caught: true }),
    ...(verdict === 'open' &&
      answer &&
      !purpose &&
      !(rival && answer.proven) && { label: headlineOf(answer) }),
    ...(rival && { rival }),
    ...(many && { many }),
    ...(right && { right }),
    ...(whole && { whole }),
    ...(typical && { typical: true as const }),
  }
}

/** The tool to show before anybody points at one: right answers held first, then no catch, then the largest saving. */
export function bestOf<T extends { answer: Answer }>(tools: T[]): T | undefined {
  const rank = ({ answer }: T): number => {
    const { tone, catch: caught } = toneOf(answer)
    return tone === 'good' ? Number(caught) : tone === 'even' ? 2 : 3
  }
  return tools.toSorted((a, b) => rank(a) - rank(b) || a.answer.change - b.answer.change)[0]
}
