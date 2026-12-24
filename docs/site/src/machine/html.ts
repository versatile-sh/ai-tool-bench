/** A piece of a page: text with its entities read, or an element with what it holds. */
export type Piece = string | Element
export type Element = { name: string; at: Record<string, string>; inside: Piece[] }

const VOID = new Set(['area', 'base', 'br', 'col', 'embed', 'hr', 'img', 'input', 'link', 'meta', 'source'])
const UNREAD = /<(script|style|template)\b[\s\S]*?<\/\1>|<!--[\s\S]*?-->/gi
const TOKEN = /<\/([a-z][\w-]*)\s*>|<([a-z][\w-]*)((?:\s+[^\s=>/]+(?:="[^"]*")?)*)\s*(\/?)>|[^<]+|</gi
const ATTRIBUTE = /([^\s=]+)(?:="([^"]*)")?/g
const NAMED: Record<string, string> = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: '\u00a0' }

export const readable = (text: string): string =>
  text.replace(/&(?:#x([\da-f]+)|#(\d+)|(\w+));/gi, (whole, hex?: string, ten?: string, name?: string) =>
    hex || ten
      ? String.fromCodePoint(Number.parseInt(hex ?? ten ?? '', hex ? 16 : 10))
      : (NAMED[name ?? ''] ?? whole),
  )

const attributesOf = (text: string): Record<string, string> =>
  Object.fromEntries(
    [...text.matchAll(ATTRIBUTE)].map(([, name = '', value = '']) => [name.toLowerCase(), readable(value)]),
  )

/** Reads the HTML that this site renders, which closes what it opens and quotes every attribute. */
export function read(html: string): Element {
  const root: Element = { name: '', at: {}, inside: [] }
  const open = [root]
  for (const [text, end, name, attributes = '', closed] of html.replace(UNREAD, '').matchAll(TOKEN)) {
    const parent = open.at(-1) ?? root
    if (end) {
      const at = open.findLastIndex((element) => element.name === end.toLowerCase())
      if (at > 0) open.length = at
    } else if (name) {
      const element: Element = { name: name.toLowerCase(), at: attributesOf(attributes), inside: [] }
      parent.inside.push(element)
      if (!closed && !VOID.has(element.name)) open.push(element)
    } else parent.inside.push(readable(text))
  }
  return root
}

/** The first element for which `is` holds, from the top of the page to its end. */
export function find(from: Element, is: (element: Element) => boolean): Element | undefined {
  for (const piece of from.inside) {
    if (typeof piece === 'string') continue
    const found = is(piece) ? piece : find(piece, is)
    if (found) return found
  }
  return undefined
}

/** All the text inside, with its own spaces and lines. */
export const textOf = (piece: Piece): string =>
  typeof piece === 'string' ? piece : piece.inside.map(textOf).join('')
