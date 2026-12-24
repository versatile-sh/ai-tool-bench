/** Where each change stands on a strip with no change in the middle; one from nothing to something ends at the right. */
export function placesAcross(changes: (number | undefined)[]): number[] {
  const extent = Math.max(1, ...changes.map((change = 0) => Math.abs(change)))
  return changes.map((change = extent) => 50 + (48 * change) / extent)
}

/** The part of a bar that a size fills, where the longest of it and of both ends takes the whole bar. */
export const filledBy = (size: number, ends: readonly number[]): number => size / Math.max(size, ...ends, 1)
