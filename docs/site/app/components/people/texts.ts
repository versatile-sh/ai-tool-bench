import { pagesOf, type Line, type Page } from '../before-after-pages.ts'

export type Note = { file: string; name: string }

/** What the judge wrote about one text: the overused words that stayed, the facts that went, what is new. */
export type Notes = { left: Note[]; lost: Note[]; added: Note[] }

/** Reads the notes of the judge, one to a line, such as "LOST height.go: never the other way round". */
export function notesOf(output: string): Notes {
  const notes: Notes = { left: [], lost: [], added: [] }
  for (const [, kind, file, name] of output.matchAll(/^(LEFT|LOST|ADDED) ([^:\n]+): (.+)$/gm))
    if (kind && file && name)
      notes[kind === 'LEFT' ? 'left' : kind === 'LOST' ? 'lost' : 'added'].push({ file, name })
  return notes
}

/** What a published change leaves in one file. */
const linesOf = (diff: string, name: string): Line[] =>
  (
    pagesOf(diff, { words: new Set(), quotes: [] }).find(({ file }) => file === name)?.stretches ?? []
  ).flatMap((stretch) =>
    stretch.kind === 'gap' ? [] : stretch.kind === 'same' ? stretch.lines : stretch.after,
  )

const placeOf = ({ runs }: Line): string =>
  runs
    .map(({ text }) => text)
    .join('')
    .split(':', 1)[0] ?? ''

/** The answers of two sides. Where each has one line for each place, the second ones follow the order of the first. */
export function answersOf(file: string, first: string, second: string): Page {
  const [before, own] = [linesOf(first, file), linesOf(second, file)]
  const order = before.map(placeOf)
  if (new Set(order).size < order.length)
    return { file, stretches: [{ kind: 'changed', before, after: own }] }
  const rank = (line: Line): number => {
    const at = order.indexOf(placeOf(line))
    return at < 0 ? order.length : at
  }
  return { file, stretches: [{ kind: 'changed', before, after: own.toSorted((a, b) => rank(a) - rank(b)) }] }
}
