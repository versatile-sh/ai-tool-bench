import type { Case, Pass } from './model.ts'

/** The rule for our own programs, on the page of the exact rules. */
export const OWN_RULE_AT =
  'https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/EXACT-RULES.md#our-own-ways-have-to-do-more'

type Counted = Pick<Pass, 'passed' | 'total'>

/** Whether a side of a test is a program or a setting that we made ourselves. */
export const isOurs = (own: string[], { tool, arms }: Pick<Case, 'tool' | 'arms'>, arm: string): boolean =>
  arms.some(({ name, ours }) => name === arm && ours) || (arm === tool && own.includes(tool))

/** What a way of our own needs beside its price: as many checked jobs as without it, and at least as many right. */
export const asOftenRight = (without: Counted, own: Counted): boolean =>
  own.total === without.total && own.passed >= without.passed
