import type { Words } from './status.ts'
import type { Item, Pass, ProjectLoss } from './model.ts'

/** The job where the side with the tool passed least often compared with the side without it. */
export type Wrong = {
  job: string
  /** What the job asks for, where `job` then names only the library it is about. */
  asks?: string
  /** How many jobs passed less often with the tool, this one among them. */
  jobs: number
  without: Pass
  own: Pass
  /** Sessions with the tool in which what the agent read did not hold what the job needs. */
  unread?: number
  why?: Words
}

export type Judged = { id: string; job: string; asks?: string; change?: number; right?: [Pass, Pass] }

const share = ({ passed, total }: Pass): number => (total ? passed / total : 0)

/** Whether the worst project only repeats the one job that went wrong: it has the same counts. */
export const saidAlready = ({ jobs, without, own }: Wrong, worst: ProjectLoss): boolean =>
  jobs === 1 &&
  [without.passed, without.total, own.passed, own.total].join() ===
    [worst.reference.passed, worst.reference.total, worst.candidate.passed, worst.candidate.total].join()

type Measured = Pick<Item, 'id' | 'metrics'>

const unreadOf = (item: Measured | undefined, metric: string | undefined, arms: string[], total: number) => {
  const [without, own] = arms.map((arm) => (metric ? item?.metrics[metric]?.[arm] : undefined))
  if (without !== 100 || own === undefined || own >= 100) return undefined
  const sessions = (total * (100 - own)) / 100
  return Math.abs(sessions - Math.round(sessions)) < 0.01 ? Math.round(sessions) : undefined
}

export function wrongOf(
  jobs: Judged[],
  items: Measured[],
  metric: string | undefined,
  arms: [without: string, own: string],
  why: Record<string, Words> = {},
): Wrong | undefined {
  const worse = jobs
    .flatMap(({ right, ...one }) =>
      right && share(right[1]) < share(right[0])
        ? [{ ...one, right, drop: share(right[0]) - share(right[1]) }]
        : [],
    )
    .toSorted((a, b) => b.drop - a.drop || (b.change ?? 0) - (a.change ?? 0))
  const [worst] = worse
  if (!worst) return undefined
  const [without, own] = worst.right
  const unread = unreadOf(
    items.find((item) => item.id === worst.id),
    metric,
    arms,
    own.total ?? 0,
  )
  const reason = why[worst.id]
  return {
    job: worst.job,
    ...(worst.asks !== undefined && { asks: worst.asks }),
    jobs: worse.length,
    without,
    own,
    ...(unread !== undefined && { unread }),
    ...(reason && { why: reason }),
  }
}
