import { inMarkdown } from './address.ts'
import { find, read, textOf, type Element, type Piece } from './html.ts'

const BLOCKS = new Set(
  'article aside blockquote dd details div dl dt figcaption figure footer form h1 h2 h3 h4 h5 h6 header hr li main nav ol p pre section summary table ul'.split(
    ' ',
  ),
)
const CONTROLS = new Set(['button', 'fieldset', 'input', 'select', 'textarea'])
/** Signs that never have a space before them, signs that never have one after them, and those of a number. */
const CLOSING = /^[\s,.;:!?)\]%”×/]/u
const OPENING = /[\s([“/]$/u
const SIGNED = /[$+−-]\d$/u

const isElement = (piece: Piece): piece is Element => typeof piece !== 'string'

/** What no reader sees, and of a part that stands twice, once for a wide and once for a narrow page, the second. */
const unseen = ({ name, at }: Element): boolean =>
  CONTROLS.has(name) ||
  at['aria-hidden'] === 'true' ||
  at['data-only'] === 'narrow' ||
  'hidden' in at ||
  'data-unwritten' in at ||
  (name === 'svg' && !at['aria-label'])

const seen = (pieces: Piece[]): Piece[] => pieces.filter((piece) => !isElement(piece) || !unseen(piece))

const isBlock = (piece: Piece): boolean =>
  isElement(piece) && (BLOCKS.has(piece.name) || seen(piece.inside).some(isBlock))

const tidy = (text: string): string => text.replace(/[^\S\n]*\n\s*|[^\S\n]+/g, ' ').trim()

const WORDS = new Set(['a', 'b', 'small', 'span', 'time'])

/** What a reader sees at the end or the start of a part, without the signs of a link or of bold text. */
const endOf = (text: string): string => text.replace(/(?:\]\([^()]*\)|\*+|`+)$/, '')
const startOf = (text: string): string => text.replace(/^[[*`]+/, '')

/** What stands between two parts that only their style keeps apart on the page. */
function between(left: string, right: string, before: Piece | undefined, after: Piece): string {
  const plain = before === undefined || (!isElement(before) && !isElement(after))
  const [end, start] = [endOf(left), startOf(right)]
  const joined = CLOSING.test(start) || OPENING.test(end) || SIGNED.test(end.slice(-1) + start.slice(0, 1))
  if (plain || !right || joined) return ''
  const words = [before, after].every((piece) => isElement(piece) && WORDS.has(piece.name))
  return words && !right.startsWith('(') && !/[,;:]$/.test(left) ? ' · ' : ' '
}

const fenced = (text: string): string => {
  const longest = Math.max(2, ...[...text.matchAll(/`+/g)].map(([run]) => run.length))
  const fence = '`'.repeat(longest + 1)
  return `${fence}text\n${text.replace(/\n+$/, '')}\n${fence}`
}

/** A text as code, with as many marks around it as it needs. */
export const quoted = (text: string): string => {
  const longest = Math.max(0, ...[...text.matchAll(/`+/g)].map(([run]) => run.length))
  const mark = '`'.repeat(longest + 1)
  return longest ? `${mark} ${text} ${mark}` : `${mark}${text}${mark}`
}

function phrase({ name, at, inside }: Element): string {
  if (name === 'br') return ' '
  if (name === 'img') return at['alt'] ? `(${at['alt']})` : ''
  if (name === 'code') return quoted(tidy(textOf({ name, at, inside })))
  const text = inline(inside)
  const label = at['aria-label']
  if (name === 'a') return at['href'] ? `[${tidy(text) || label}](${inMarkdown(at['href'])})` : text
  if (name === 'strong') return tidy(text) && `**${tidy(text)}**`
  if (name === 'q') return tidy(text) && `“${tidy(text)}”`
  return tidy(text) || at['role'] !== 'img' || !label ? text : `(${label})`
}

/** A quoted text can hold the signs of a link. On the page they are only signs, so they must not lead anywhere here. */
const unlinked = (text: string): string => text.replaceAll('](', ']\\(')

function inline(pieces: Piece[]): string {
  let out = ''
  let before: Piece | undefined
  for (const piece of seen(pieces)) {
    const text = isElement(piece) ? phrase(piece) : unlinked(piece)
    out += between(out, text, before, piece) + text
    if (text) before = piece
  }
  return out
}

const line = (pieces: Piece[]): string => tidy(inline(pieces))

const indented = (text: string, by = 2): string => text.replace(/\n(?=[^\n])/g, `\n${' '.repeat(by)}`)

/** The pieces of a list or a table that stand in it, also when a group holds them. */
const held = (pieces: Piece[], names: string[]): Element[] =>
  seen(pieces)
    .filter(isElement)
    .flatMap((piece) => (names.includes(piece.name) ? [piece] : held(piece.inside, names)))

const row = (cells: string[], width = cells.length): string =>
  `| ${Array.from({ length: width }, (_, at) => (cells[at] ?? '').replaceAll('|', '\\|')).join(' | ')} |`

const grid = (rows: string[][]): string[] => {
  const width = Math.max(0, ...rows.map((cells) => cells.length))
  const [head = [], ...body] = rows
  return width === 0
    ? []
    : [row(head, width), `|${' --- |'.repeat(width)}`, ...body.map((cells) => row(cells, width))]
}

type Pair = { term: string; values: Piece[][] }

function pairsIn(pieces: Element[]): Pair[] {
  const out: Pair[] = []
  let named = false
  for (const { name, inside } of pieces) {
    const last = out.at(-1)
    if (name === 'dd') (last ?? out[out.push({ term: '', values: [] }) - 1])?.values.push(inside)
    else if (last && named) last.term = [last.term, line(inside)].filter(Boolean).join(', ')
    else out.push({ term: line(inside), values: [] })
    named = name === 'dt'
  }
  return out
}

/** A list of terms. One with several values for a term is a table, and its hidden first row names the columns. */
function pairs({ inside }: Element): string[] {
  const found = pairsIn(held(inside, ['dt', 'dd']))
  const heading = inside.filter(isElement).find(({ at }) => at['aria-hidden'] === 'true')
  if (heading && found.some(({ values }) => values.length > 1)) {
    const names = held(heading.inside, ['dt', 'dd']).map((cell) => line(cell.inside))
    const rows = found.map(({ term, values }) => [term].concat(values.map(line)))
    return [grid([names].concat(rows)).join('\n')]
  }
  const items = found.map(({ term, values }) => {
    const parts = values.map((value) => blocks(value))
    const [first = '', ...rest] = parts.every((part) => part.length < 2)
      ? [parts.flat().join(' · ')]
      : parts.flat()
    return indented([`- ${term ? `${term}: ` : ''}${first}`].concat(rest).join('\n\n'))
  })
  return items.length > 0 ? [items.join('\n')] : []
}

/** The text of a cell, with an empty one for each further column that it covers. */
const cellsOf = ({ at, inside }: Element): string[] =>
  [line(inside)].concat(Array.from({ length: Number(at['colspan'] ?? 1) - 1 }, () => ''))

function table({ inside }: Element): string[] {
  const rows = held(inside, ['tr']).map((cells) => held(cells.inside, ['th', 'td']).flatMap(cellsOf))
  const caption = held(inside, ['caption']).map(({ inside: own }) => line(own))
  const written = grid(rows)
  return written.length > 0 ? [...caption, written.join('\n')] : []
}

/** Blocks that need lines of their own inside an entry of a list. */
const OWN_LINES = /^(?:#|\||```|> |- |\d+\. )/

function list({ name, inside }: Element): string[] {
  const items = held(inside, ['li']).map(({ inside: own }, index) => {
    const [first = '', ...rest] = blocks(own)
    const tight =
      !first.startsWith('#') && rest.every((part) => !OWN_LINES.test(part) && !part.includes('\n'))
    const text = [first].concat(rest).join(tight ? ' ' : '\n\n')
    const mark = name === 'ol' ? `${index + 1}. ` : '- '
    return indented(`${mark}${text}`, mark.length)
  })
  return items.length > 0 ? [items.join('\n')] : []
}

function block(element: Element): string[] {
  const { name, at, inside } = element
  if (/^h[1-6]$/.test(name)) return [`${'#'.repeat(Number(name[1]))} ${line(inside)}`]
  if (name === 'pre') return textOf(element).trim() ? [fenced(textOf(element))] : []
  if (name === 'ul' || name === 'ol') return list(element)
  if (name === 'dl') return pairs(element)
  if (name === 'table') return table(element)
  if (name === 'summary') return line(inside) ? [`**${line(inside)}**`] : []
  if (name === 'blockquote') return [blocks(inside).join('\n\n').replace(/^/gm, '> ')]
  if (name === 'hr') return ['---']
  if (at['role'] === 'group' && at['aria-label']) return [`**${at['aria-label']}**`, ...blocks(inside)]
  if (name !== 'nav') return blocks(inside)
  const links = held(inside, ['a']).map((link) => phrase(link))
  return links.length > 0 ? [`${at['aria-label'] ? `${at['aria-label']}: ` : ''}${links.join(' · ')}`] : []
}

function blocks(pieces: Piece[]): string[] {
  const out: string[] = []
  let run: Piece[] = []
  const flush = () => {
    const text = line(run)
    if (text) out.push(text)
    run = []
  }
  for (const piece of seen(pieces)) {
    if (!isElement(piece) || !isBlock(piece)) {
      run.push(piece)
      continue
    }
    flush()
    out.push(...block(piece))
  }
  flush()
  return out
}

/** What stands above a page of Markdown: names with their values. */
export type Head = [name: string, value: string | undefined][]

const headOf = (rows: Head): string =>
  [
    '---',
    ...rows.flatMap(([name, value]) => (value ? [`${name}: ${JSON.stringify(tidy(value))}`] : [])),
    '---',
  ].join('\n')

/** The text of a rendered page as Markdown: what stands between its header and its footer, in the same order and words. */
export function toMarkdown(
  html: string,
  head: (page: { title: string; about: string; language: string }) => Head,
) {
  const page = read(html)
  const main = find(page, ({ name }) => name === 'main') ?? page
  const title = find(page, ({ name }) => name === 'title')
  const about = find(page, ({ name, at }) => name === 'meta' && at['name'] === 'description')
  const language = find(page, ({ name }) => name === 'html')?.at['lang'] ?? 'en'
  const rows = head({ title: title ? textOf(title) : '', about: about?.at['content'] ?? '', language })
  return `${[headOf(rows), ...blocks(main.inside)].join('\n\n')}\n`
}
