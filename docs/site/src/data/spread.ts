/** How values are spread: count, mean, median, middle half, p90, range and total. */
export type Spread = {
  n: number
  mean: number
  median: number
  p25: number
  p75: number
  p90: number
  min: number
  max: number
  total: number
}

export const round = (value: number): number => Math.round(value * 1e4) / 1e4

/** The value that a share of the sorted values does not exceed, on a straight line between the two nearest. */
export function percentile(sorted: number[], share: number): number {
  const at = share * (sorted.length - 1)
  const low = sorted[Math.floor(at)] ?? Number.NaN
  const high = sorted[Math.ceil(at)] ?? low
  return low + (high - low) * (at - Math.floor(at))
}

export function spreadOf(values: number[]): Spread | undefined {
  if (values.length === 0) return undefined
  const sorted = values.toSorted((a, b) => a - b)
  const total = sorted.reduce((sum, value) => sum + value, 0)
  const at = (share: number) => round(percentile(sorted, share))
  return {
    n: sorted.length,
    mean: round(total / sorted.length),
    median: at(0.5),
    p25: at(0.25),
    p75: at(0.75),
    p90: at(0.9),
    min: at(0),
    max: at(1),
    total: round(total),
  }
}
