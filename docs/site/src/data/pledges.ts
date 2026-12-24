import type { Case, Item, Pledge } from './model.ts'

/** The promises in the order a reader wants them, and the item that shows one of them broken. */
export type Kept = { rows: Pledge[]; broken: number; example?: Item }

export const isBroken = ({ passed, total }: Pledge): boolean => passed < total

/** The example is the shortest text that breaks the promise about saying what was cut, or the first broken one. */
export function pledgesOf({
  pledges,
  items,
  arms,
}: Pick<Case, 'pledges' | 'items' | 'arms'>): Kept | undefined {
  if (pledges.length === 0) return undefined
  const base = arms.find((arm) => arm.role === 'baseline')?.name ?? ''
  const broken = pledges.filter(isBroken)
  const lead = broken.find((one) => one.check === 'announced') ?? broken[0]
  const size = (item: Item): number => item.texts[base]?.[0]?.characters ?? Number.MAX_SAFE_INTEGER
  const [example] = items
    .filter(
      (item) =>
        lead?.broken.includes(item.id) &&
        [base, lead.arm].every((arm) => item.texts[arm]?.[0] && !item.texts[arm][0].withheld),
    )
    .toSorted((a, b) => size(a) - size(b))
  const rank = (one: Pledge): number => (one === lead ? 0 : isBroken(one) ? 1 : 2)
  return {
    rows: pledges.toSorted((a, b) => rank(a) - rank(b)),
    broken: broken.length,
    ...(example && { example }),
  }
}
