import type { ReactNode } from 'react'
import { Swap } from '../../kit/swap.tsx'

/** One of a few recorded things at a time, in a place that has the size of the largest, so that a choice moves nothing around it. The text of the page for machines has only the chosen one. */
export function Turns<One>({
  of,
  keyOf,
  chosen,
  children,
}: {
  of: One[]
  keyOf: (one: One) => string
  chosen: string
  children: (one: One) => ReactNode
}) {
  return (
    <Swap
      className="y-turns"
      value={chosen}
      of={of.map((one) => ({
        value: keyOf(one),
        show: <div data-unwritten={keyOf(one) === chosen ? undefined : ''}>{children(one)}</div>,
      }))}
    />
  )
}
