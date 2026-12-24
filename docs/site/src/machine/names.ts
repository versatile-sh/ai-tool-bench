/** The line of each name in a text with one name on each line; empty lines and lines that start with # hold none. */
function linesOf(text: string): Map<string, number> {
  const lines = new Map<string, number>()
  for (const [index, line] of text.split('\n').entries()) {
    const name = line.trim().toLowerCase()
    if (name && !name.startsWith('#') && !lines.has(name)) lines.set(name, index + 1)
  }
  return lines
}

/** Finds the first of the names that a page holds as a whole word, and says in which line of its own text it stands. */
export function nameFinder(names: string): (page: string) => number | undefined {
  const lines = linesOf(names)
  if (lines.size === 0) throw new Error('There is no name to look for.')
  const any = [...lines.keys()].map((name) => name.replace(/[\\^$.*+?()[\]{}|]/g, '\\$&')).join('|')
  const pattern = new RegExp(`(?<!\\w)(?:${any})(?!\\w)`, 'i')
  return (page) => {
    const found = pattern.exec(page)
    return found ? (lines.get(found[0].toLowerCase()) ?? 0) : undefined
  }
}
