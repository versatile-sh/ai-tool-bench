import { testPath } from '../../../src/data/paths.ts'
import type { Comparison } from '../../../src/data/model.ts'
import type { Passed } from '../../../src/data/proofs.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import { suites } from '../../../src/suites.ts'

export const TEST = 'small-start'
export const AGAIN = 'small-start-again'
const PRICE = 'cost in dollars'
const SOON = 'cost right after another session in dollars'

/** What a smaller start of Claude Code changed: the price of all jobs, alone and soon after another session, and the right jobs. */
export type Start = {
  change: number
  /** Less than an hour after another session. */
  soon: number
  right: [without: Passed, own: Passed]
}

export type SmallStart = {
  four: Start
  gentle?: Start
  jobs: number
  projects: number
  href: string
  gone: string
  /** The right jobs of the gentle start in the second test, with new jobs. */
  again?: { right: Start['right']; href: string }
}

/** Only a start whose two prices are proven and whose right jobs held is worth a choice. */
function startOf(comparison: Comparison | undefined): Start | undefined {
  const [price, soon] = [comparison?.metrics[PRICE], comparison?.metrics[SOON]]
  const right = comparison?.outcomes[0]
  if (price?.verdict !== 'improves' || soon?.verdict !== 'improves' || !right) return undefined
  if (right.verdict !== 'held' && right.verdict !== 'better') return undefined
  if (price.totalChange === undefined || soon.totalChange === undefined) return undefined
  return {
    change: price.totalChange,
    soon: soon.totalChange,
    right: [right.reference, right.candidate],
  }
}

function repeated(): SmallStart['again'] {
  const [suite] = suites
  const right =
    suite && caseOf(suite, AGAIN, TEST)?.comparisons.find((one) => one.arm === 'gentle')?.outcomes[0]
  return right && { right: [right.reference, right.candidate], href: testPath(suite.id, TEST, AGAIN) }
}

/** The smaller starts of Claude Code as a choice of the person, once their recording proves something. */
export function smallStart(): SmallStart | undefined {
  const [suite] = suites
  const entry = suite && caseOf(suite, TEST, TEST)
  const against = (arm: string) =>
    entry?.comparisons.find((one) => one.arm === arm && one.against === 'nothing')
  const own = against('four-tools')
  const four = startOf(own)
  const price = own?.metrics[PRICE]
  if (!suite || !four || !price) return undefined
  return {
    four,
    gentle: startOf(against('gentle')),
    jobs: price.n,
    projects: price.independent ?? price.n,
    href: testPath(suite.id, TEST, TEST),
    again: repeated(),
    gone: `${suite.repository}/blob/main/sessions/small-start/README.md#what-is-gone`,
  }
}
