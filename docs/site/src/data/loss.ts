/** What is gone of the things a test looks for, sized by its share; `part` of `of` when a number is worth saying. */
type Plain = 'none' | 'little' | 'some' | 'all'
export type Loss = { [Size in Plain]: { size: Size } }[Plain] | { size: 'much'; part: number; of: number }

/** Below this share almost all is still there. */
export const LITTLE = 0.02

const SOME = 0.1
const ALL = 0.95
const CLOSE = 0.035

/** One rule for every tool: the words of a loss follow its share. */
export function lossOf(share: number): Loss {
  if (share <= 0) return { size: 'none' }
  if (share < LITTLE) return { size: 'little' }
  if (share <= SOME) return { size: 'some' }
  if (share >= ALL) return { size: 'all' }
  const of = Math.round(1 / share)
  if (of >= 2 && Math.abs(1 / of - share) <= CLOSE) return { size: 'much', part: 1, of }
  return { size: 'much', part: Math.round(share * 10), of: 10 }
}

/** A loss that is small beside a saving, as a link or a heading is: up to where the words say how many. */
export const isSmallLoss = (share: number): boolean => share <= SOME

type Held = { value: number; of?: number }

/** The share of what one side held that the other side no longer holds. */
export function shareLost(without: Held, own: Held): number {
  const held = ({ value, of }: Held): number => (of ? value / of : value)
  return held(without) > 0 ? Math.max(0, 1 - held(own) / held(without)) : 0
}
