import type { Case } from './model.ts'
import { METRICS } from './scorecard.ts'

/** The two times of a whole job that a test can ask about, the wait for the model first. */
export const TIMES = [
  { id: 'wait', metric: METRICS.modelTime },
  { id: 'total', metric: METRICS.total },
] as const

export type TimeId = (typeof TIMES)[number]['id']

/** The one time that the pages of a test show: the one that it asked about, else the first that it has. */
export function timeOf(entry: Pick<Case, 'comparisons' | 'metrics'>): (typeof TIMES)[number] | undefined {
  const asked = TIMES.find(({ metric }) =>
    entry.comparisons.some(({ metrics }) => (metrics[metric]?.verdict ?? 'no data') !== 'no data'),
  )
  return asked ?? TIMES.find(({ metric }) => entry.metrics.some(({ name }) => name === metric))
}
