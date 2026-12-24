import { toLines, type Segment } from './facts.ts'

/** A few lines of a text: from which line, and whether the text goes on. */
export type Excerpt = { from: number; lines: Segment[][]; more: boolean }

const CUT = '…'

/** The start of a line, as far as there is room, with a sign where it was cut. */
export function shortened(line: Segment[], room: number): Segment[] {
  const out: Segment[] = []
  let left = room
  for (const piece of line) {
    if (piece.text.length <= left) out.push(piece)
    else return [...out, { ...piece, text: `${piece.text.slice(0, Math.max(0, left))}${CUT}` }]
    left -= piece.text.length
  }
  return out
}

const marked = (line: Segment[], arm: string): boolean => line.some((piece) => piece.lost?.includes(arm))

/** The start of a text, or with `lostIn` the lines around the first fact that the side no longer has. */
export function excerptOf(
  pieces: Segment[],
  { rows, characters, lostIn }: { rows: number; characters: number; lostIn?: string },
): Excerpt {
  const all = toLines(pieces)
  const first = lostIn === undefined ? -1 : all.findIndex((line) => marked(line, lostIn))
  const from = Math.max(0, first - 1)
  const lines: Segment[][] = []
  let left = characters
  for (const line of all.slice(from, from + rows)) {
    const length = line.reduce((sum, piece) => sum + piece.text.length, 0)
    lines.push(length > left ? shortened(line, left) : line)
    left -= length
    if (left <= 0) break
  }
  return { from: from + 1, lines, more: left < 0 || from + lines.length < all.length }
}
