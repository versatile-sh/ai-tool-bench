import type { Item } from './model.ts'
import { sessionsOf } from './recorded.ts'

/** How much stands behind one result: its jobs or texts, and the sessions with an AI of the two sides it compares. */
export type Tested = {
  examples: number
  /** None where no AI ran and only the texts were compared. */
  sessions: number
}

type Counted = Pick<Item, 'metrics' | 'outcomes' | 'ran'>

const only = <T>(of: Record<string, T>, arms: string[]): Record<string, T> =>
  Object.fromEntries(Object.entries(of).filter(([arm]) => arms.includes(arm)))

/** Counts what two sides of a test did, from the jobs of its recording: another side of the same test never counts. */
export function testedOf(
  items: Counted[],
  arms: [without: string, own: string],
  { model, metric }: { model: boolean; metric?: string },
): Tested {
  if (!model)
    return {
      examples: items.filter(({ metrics }) =>
        arms.every((arm) => metric !== undefined && metrics[metric]?.[arm] !== undefined),
      ).length,
      sessions: 0,
    }
  const own = items.map(({ outcomes, ran }) => ({
    outcomes: Object.fromEntries(
      Object.entries(outcomes).map(([check, sides]) => [check, only(sides, arms)]),
    ),
    ...(ran && { ran: only(ran, arms) }),
  }))
  const both = own.filter(({ outcomes, ran }) =>
    arms.every((arm) => (ran ? ran[arm] : Object.values(outcomes).some((sides) => sides[arm]))),
  )
  return { examples: both.length, sessions: sessionsOf(both) }
}
