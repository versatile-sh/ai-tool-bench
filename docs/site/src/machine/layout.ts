/** Writes JSON with one entry on a line down to `depth`, so that a program can cut it by lines and a reader can follow it. */
export function layout(value: unknown, depth = 2, indent = ''): string {
  if (depth === 0 || typeof value !== 'object' || value === null) return JSON.stringify(value) ?? 'null'
  const isList = Array.isArray(value)
  const inner = `${indent}  `
  const rows = isList
    ? value.map((entry: unknown) => layout(entry, depth - 1, inner))
    : Object.entries(value).flatMap(([name, entry]: [string, unknown]) =>
        entry === undefined ? [] : [`${JSON.stringify(name)}: ${layout(entry, depth - 1, inner)}`],
      )
  const [open, close] = isList ? ['[', ']'] : ['{', '}']
  return rows.length === 0
    ? `${open}${close}`
    : `${open}\n${rows.map((row) => `${inner}${row}`).join(',\n')}\n${indent}${close}`
}
