import type { Pass, Standing } from '../../../src/data/model.ts'
import { FIRST_CHECK } from '../../../src/data/answers.ts'
import { METRICS } from '../../../src/data/scorecard.ts'

/** The sides of a test about remembering, always in this order, so that each one is found at the same place. */
const ORDER = ['nothing', 'own-memory', 'ai-memory', 'old-session']

/** The tests of such a tool: the main question first, and last the one that only asks what it costs to have it. */
const TESTS = ['memory-said', 'memory-found', 'memory-changed', 'memory-not-needed']

export type RightWay = {
  arm: string
  /** The jobs that our hidden check let pass; absent in a test where both counts are the same on every side. */
  checked?: Pass
  /** The jobs that the check let pass and that the readers called right, too. */
  right: Pass
  each: number
  /** How far the price is from the side with nothing, in per cent; absent for that side. */
  change?: number
}

export const byQuestion = <T extends { id: string }>(tests: T[]): T[] =>
  tests.toSorted((a, b) => TESTS.indexOf(a.id) - TESTS.indexOf(b.id))

/** How many jobs came out right on every side of one test, with the price beside it. */
export function rightWays(standings: Pick<Standing, 'arm' | 'quality' | 'scores'>[]): RightWay[] {
  const found = ORDER.flatMap((arm) => {
    const side = standings.find((one) => one.arm === arm)
    const [checked, right] = [side?.quality[FIRST_CHECK], side?.quality['right answer']]
    const each = side?.scores[METRICS.price]?.mean
    return checked && right && each !== undefined ? [{ arm, checked, right, each }] : []
  })
  const base = found.find(({ arm }) => arm === ORDER[0])?.each
  const twice = found.some(({ checked, right }) => checked.passed !== right.passed)
  return found.map(({ arm, checked, right, each }) => {
    const way: RightWay = { arm, right, each }
    if (twice) way.checked = checked
    if (base && arm !== ORDER[0]) way.change = 100 * (each / base - 1)
    return way
  })
}
