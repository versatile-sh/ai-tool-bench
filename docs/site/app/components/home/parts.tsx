const PIECES = /("(?:[^"\\]|\\.)*"|\s+)/

function kindOf(piece: string, first: boolean): string {
  if (first) return 'program'
  if (piece.startsWith('"')) return 'string'
  if (piece.startsWith('-')) return 'flag'
  return /[./]/.test(piece) ? 'path' : 'word'
}

/** A command in its colours: the program, its flags, its strings and its files. */
export function Command({ children }: { children: string }) {
  const pieces = children.split(PIECES).filter(Boolean)
  const program = pieces.findIndex((piece) => !/^\s+$/.test(piece))
  return (
    <code className="hf-command">
      {pieces.map((piece, index) =>
        /^\s+$/.test(piece) ? (
          ' '
        ) : (
          <span key={index} data-code={kindOf(piece, index === program)}>
            {piece}
          </span>
        ),
      )}
    </code>
  )
}
