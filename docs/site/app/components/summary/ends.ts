/** How many tests of one kind stand on the page; a link leads to the others. */
export const FEW = 2

/** The best test and the worst one: the one that loses most, or while none loses anything the one that shortens least. */
export function endsOf<T extends { change: number; lost: number }>(bestFirst: T[]): T[] {
  const [best, ...others] = bestFirst
  if (!best || others.length < FEW) return bestFirst
  const worst = others.reduce((a, b) => ((b.lost - a.lost || b.change - a.change) > 0 ? b : a))
  return [best, worst]
}
