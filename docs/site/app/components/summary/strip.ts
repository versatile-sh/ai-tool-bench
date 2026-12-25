import type { Words } from '../../../src/data/status.ts'

/** One job on the strip: what it is called and how far its price moved, in per cent. */
export type Point = { name: Words; change: number; tone?: 'good' | 'bad' }

/** A dot by its place: `x` in per cent of the strip, `row` how many dots stand under it. */
export type Dot = { x: number; row: number; tone?: 'good' | 'bad' }

/** Dots that stand side by side on the widest strip before they stack. */
const COLUMNS = 80

/** Half the price is as far from the line as twice the price. */
const doublings = (change: number): number => Math.log2(Math.max(0.05, 1 + change / 100))

export type Strip = {
  dots: Dot[]
  tallest: number
  /** What the two ends of the strip stand for, in per cent. */
  ends: [less: number, more: number]
  /** Where the typical job stands. */
  typical?: number
}

/** Every job as a dot: less than without the tool on the left, more on the right, no change in the middle. */
export function stripOf(points: Pick<Point, 'change' | 'tone'>[], typical?: number): Strip | undefined {
  if (points.length === 0) return undefined
  const farthest = Math.max(...points.map(({ change }) => Math.abs(doublings(change))))
  const reach = Math.max(0.25, Math.ceil(farthest * 4.4) / 4)
  const placeOf = (change: number): number => 50 + (50 * doublings(change)) / reach
  const heights = new Map<number, number>()
  const dots = points
    .toSorted((a, b) => a.change - b.change)
    .map(({ change, tone }): Dot => {
      const column = Math.round((placeOf(change) / 100) * COLUMNS)
      const row = heights.get(column) ?? 0
      heights.set(column, row + 1)
      return { x: (100 * column) / COLUMNS, row, tone }
    })
  return {
    dots,
    tallest: Math.max(...heights.values()),
    ends: [100 * (2 ** -reach - 1), 100 * (2 ** reach - 1)],
    ...(typical !== undefined && { typical: Math.min(100, Math.max(0, placeOf(typical))) }),
  }
}

/** The job that gained most and the one that lost most; with a single job there is no second one. */
export function extremes(points: Point[]): [best: Point, worst: Point] | undefined {
  const sorted = points.toSorted((a, b) => a.change - b.change)
  const [best, worst] = [sorted[0], sorted.at(-1)]
  return best && worst && sorted.length > 1 ? [best, worst] : undefined
}
