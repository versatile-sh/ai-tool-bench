import type { CallRow, Select } from './data.server.ts'

/** A call with a command to type and a number to show. */
export type Shown = CallRow & Required<Pick<CallRow, 'typed' | 'brief'>>

const isShown = (row: CallRow): row is Shown => row.typed !== undefined && row.brief !== undefined

/**
 * The two commands of the example: one that goes to a tool today, and one that stays alone although a tool would
 * make it shorter, because something is lost. The same tool on both sides says most.
 */
export function pairOf({ on, off }: Pick<Select, 'on' | 'off'>): { handed?: Shown; alone?: Shown } {
  const handed = on.filter(isShown).find(({ tool }) => tool !== undefined)
  const lossy = off
    .flatMap(({ reason, rows }) => (reason === 'no-quality' ? rows : []))
    .filter(isShown)
    .filter(({ change }) => change < 0)
    .toSorted(
      (a, b) => Number(b.tool === handed?.tool) - Number(a.tool === handed?.tool) || a.change - b.change,
    )
  return { handed, alone: lossy[0] }
}
