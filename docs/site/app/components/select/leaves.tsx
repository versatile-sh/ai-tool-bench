import type { ReactNode } from 'react'

/**
 * The mark of our program as two cards: the black leaf is what Claude has, the pink one is the tool. They hold each
 * other when the tool is used and stand apart when it is not. `beside` and `below` stand in the two free corners.
 */
export function Leaves({
  black,
  pink,
  beside,
  below,
  joined,
}: Record<'black' | 'pink' | 'beside', ReactNode> & { below?: ReactNode; joined: boolean }) {
  return (
    <div className="ren-leaves" data-joined={joined || undefined}>
      <div className="ren-black">{black}</div>
      <div className="ren-pink">{pink}</div>
      <div className="ren-beside">{beside}</div>
      {below && <div className="ren-below">{below}</div>}
    </div>
  )
}
