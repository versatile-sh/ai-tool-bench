import type { Answer } from './scorecard.ts'

/** Up to this change, in per cent, the end of a range is near enough to no change to say what is ruled out. */
export const NEAR = 10

const FLAT = 0.05

/** The largest saving and the largest extra that a range still holds, in per cent, each only where it is small. */
export type Excluded = { less?: number; more?: number }

const near = (size: number): boolean => size >= FLAT && size <= NEAR

/** What a finished test without a verdict rules out all the same; nothing where its range is wide on both sides. */
export function excludedOf({ proven, spoiled, early, few, interval }: Answer): Excluded | undefined {
  if (proven || spoiled || early || few || !interval) return undefined
  return nearOf(interval)
}

/** The ends of a range that lie near to no change. */
export function nearOf([low, high]: [number, number]): Excluded | undefined {
  const less = near(-low) && { less: -low }
  const more = near(high) && { more: high }
  return less || more ? { ...less, ...more } : undefined
}
