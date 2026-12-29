import { startPrices } from '../../../src/data/choices.server.ts'
import type { Case, Comparison, Paired } from '../../../src/data/model.ts'
import { asOftenRight } from '../../../src/data/own.ts'
import { testPath } from '../../../src/data/paths.ts'
import { PROGRAM_ID } from '../../../src/data/program.ts'
import type { Passed } from '../../../src/data/proofs.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import type { StartChange } from '../../../src/data/start-prices.ts'
import { suites } from '../../../src/suites.ts'

/** The test with every part of our program on, and the one with what we recommend and the usual start. */
export type WholeId = 'overall' | 'overall-usual-start'

/** The number for what we recommend takes the main place once it is published; the other one then stands beside it. */
const WHOLE_TESTS: WholeId[] = ['overall-usual-start', 'overall']

/** The second test of the smaller start alone, and its side. */
const START_TEST = 'small-start-again'
const START_SIDE = 'gentle'
const START_TOOL = 'small-start'

const PLAIN = 'plain'
const CENTS = 100
const PRICE = 'cost in dollars'
const SOON = 'cost right after another session in dollars'

/** What a price did: proven lower, proven higher, or neither. */
export type Moved = 'less' | 'more' | 'open'

/** How the test ended: a proven loss of right jobs stands before any price. */
export type Ending = 'lost' | 'dearer' | 'open' | 'risky' | 'cheaper'

type Price = { change: number; moved: Moved }

/** What a job costs on average on both sides, in cents. */
export type Cents = { without: number; own: number; saved: number }

type Money = {
  all: Cents
  kinds: (Cents & { kind: string })[]
  /** What the jobs save in which only the smaller start is at work; it stands for the start in every job. */
  start?: Cents & { kind: string }
}

/** What the smaller start did alone, in a test of its own. */
export type StartAlone = {
  price: Price
  soon?: Price
  /** The price when another session had stored all of the start before. */
  stored?: StartChange
  right: [without: Passed, own: Passed]
  /** Whether the test excludes a loss of right jobs. */
  held: boolean
  href: string
}

/** What one kind of job costs less in a first session, and soon after another one. */
export type Gain = { kind: string; price: Price; soon?: Price }

export type Whole = {
  id: WholeId
  ending: Ending
  price: Price
  /** Less than an hour after another session. */
  soon?: Price
  /** The change of each kind of job, the largest saving first. */
  gains: Gain[]
  money?: Money
  /** The same money less than an hour after another session. */
  moneySoon?: Money
  right: [without: Passed, own: Passed]
  /** The check holds the work, and only the stricter rule for our own ways makes it yellow. */
  strict?: boolean
  jobs: number
  projects: number
  href: string
  startAlone?: StartAlone
}

const MOVES: Partial<Record<Paired['verdict'], Moved>> = { improves: 'less', worsens: 'more' }

/** From the totals where they are known, so that a change is not rounded a second time. */
const priceOf = (paired: Paired | undefined): Price | undefined => {
  if (paired?.totalChange === undefined) return undefined
  const { totalChange, referenceTotal, candidateTotal, verdict } = paired
  const change =
    referenceTotal && candidateTotal !== undefined
      ? CENTS * (candidateTotal / referenceTotal - 1)
      : totalChange
  return { change, moved: MOVES[verdict] ?? 'open' }
}

function centsOf(paired: Paired | undefined): Cents | undefined {
  if (!paired?.n || paired.referenceTotal === undefined || paired.candidateTotal === undefined)
    return undefined
  const without = (CENTS * paired.referenceTotal) / paired.n
  const own = (CENTS * paired.candidateTotal) / paired.n
  return { without, own, saved: without - own }
}

function moneyOf(own: Comparison | undefined, metric: string, smaller: boolean): Money | undefined {
  const all = centsOf(own?.metrics[metric])
  if (!own || !all) return undefined
  const kinds = own.groups
    .flatMap(({ name: kind, metrics }) => {
      const cents = centsOf(metrics[metric])
      return cents ? [Object.assign({ kind }, cents)] : []
    })
    .toSorted((a, b) => b.saved - a.saved)
  const plain =
    smaller && own.metrics[metric]?.verdict === 'improves'
      ? kinds.find(({ kind }) => kind === PLAIN)
      : undefined
  return { all, kinds, start: plain && plain.saved > 0 && plain.saved < all.saved ? plain : undefined }
}

const gainsOf = (own: Comparison | undefined): Gain[] =>
  (own?.groups ?? [])
    .flatMap(({ name: kind, metrics }) => {
      const price = priceOf(metrics[PRICE])
      return price ? [{ kind, price, soon: priceOf(metrics[SOON]) }] : []
    })
    .toSorted((a, b) => a.price.change - b.price.change)

/** The numbers of a finished recording with all parts of our program on, whatever came out; a first part says nothing. */
export function readWhole(
  entry: Pick<Case, 'comparisons' | 'harness'> | undefined,
  href: string,
  id: WholeId = 'overall',
): Whole | undefined {
  const own = entry?.comparisons.find(({ arm, against }) => arm === PROGRAM_ID && against === 'nothing')
  const [paired, right] = [own?.metrics[PRICE], own?.outcomes[0]]
  const price = priceOf(paired)
  if (!paired || !price || !right || entry?.harness.provisional) return undefined
  const kept = right.verdict === 'held' || right.verdict === 'better'
  const ending = (): Ending => {
    if (right.verdict === 'worse') return 'lost'
    if (price.moved === 'more') return 'dearer'
    if (price.moved === 'open') return 'open'
    return kept && asOftenRight(right.reference, right.candidate) ? 'cheaper' : 'risky'
  }
  const smaller = id === 'overall'
  return {
    id,
    ending: ending(),
    price,
    soon: priceOf(own?.metrics[SOON]),
    gains: gainsOf(own),
    money: moneyOf(own, PRICE, smaller),
    moneySoon: moneyOf(own, SOON, smaller),
    right: [right.reference, right.candidate],
    ...(kept && ending() === 'risky' && { strict: true }),
    jobs: paired.n,
    projects: paired.independent ?? paired.n,
    href,
  }
}

/** The second test of the smaller start alone, once it is complete. */
export function readStart(
  entry: Pick<Case, 'comparisons' | 'harness'> | undefined,
  href: string,
  stored?: StartChange,
): StartAlone | undefined {
  const own = entry?.comparisons.find(({ arm, against }) => arm === START_SIDE && against === 'nothing')
  const [price, right] = [priceOf(own?.metrics[PRICE]), own?.outcomes[0]]
  if (!price || !right || entry?.harness.provisional) return undefined
  return {
    price,
    soon: priceOf(own?.metrics[SOON]),
    stored,
    right: [right.reference, right.candidate],
    held: right.verdict === 'held' || right.verdict === 'better',
    href,
  }
}

/** The numbers for the whole of our program whose recordings are published, the main one first. */
export function wholes(): Whole[] {
  const [suite] = suites
  if (!suite) return []
  return WHOLE_TESTS.flatMap((id) => {
    const found = readWhole(caseOf(suite, id, PROGRAM_ID), testPath(suite.id, PROGRAM_ID, id), id)
    if (!found) return []
    if (id !== 'overall') return [found]
    const again = caseOf(suite, START_TEST, START_TOOL)
    const counted = startPrices().find(({ test, side }) => test === START_TEST && side === START_SIDE)
    const startAlone = readStart(again, testPath(suite.id, START_TOOL, START_TEST), counted?.stored)
    return [{ ...found, startAlone }]
  })
}
