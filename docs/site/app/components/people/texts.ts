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
