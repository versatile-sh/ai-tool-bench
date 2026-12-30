/** A coloured text: the text itself, never changed, and for each run its length and one letter for its colour. */
export type Painted = { text: string; runs: string }

/** A run of a coloured text. `kind` is the letter of its colour, left out for plain text. */
export type Piece = { text: string; kind?: string }

export const PLAIN = 'x'
export const LOST = 'X'

/** Cuts a coloured text back into its runs. */
export function piecesOf({ text, runs }: Painted): Piece[] {
  const out: Piece[] = []
  let at = 0
  for (const [, length, kind] of runs.matchAll(/(\d+)(\D)/g)) {
    const part = text.slice(at, (at += Number(length)))
    out.push(kind === PLAIN ? { text: part } : { text: part, kind })
  }
  if (at < text.length) out.push({ text: text.slice(at) })
  return out
}
