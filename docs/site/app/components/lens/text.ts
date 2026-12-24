export type Fact = { text: string; line: number; wholeStart: boolean; wholeEnd: boolean }

const WORD = /[\p{L}\p{Nd}_]/u

const joined = (text: string, at: number): boolean =>
  at > 0 && at < text.length && WORD.test(text[at - 1] ?? '') && WORD.test(text[at] ?? '')

/** The facts of a text counted as the instrument counts them: line by line, each value once. */
export function factsOf(pattern: string, original: string): Fact[] {
  const expression = new RegExp(pattern.replaceAll('(?P<', '(?<'), 'gdu')
  const found = new Map<string, Fact>()
  original.split('\n').forEach((line, index) => {
    for (const hit of line.matchAll(expression)) {
      const range = hit.indices?.[1] ?? hit.indices?.[0]
      if (!range || range[0] === range[1]) continue
      const [from, to] = range
      const text = line.slice(from, to)
      const wholeStart = !joined(line, from)
      const wholeEnd = !joined(line, to)
      const known = found.get(text)
      if (!known) found.set(text, { text, line: index, wholeStart, wholeEnd })
      else {
        known.wholeStart &&= wholeStart
        known.wholeEnd &&= wholeEnd
      }
    }
  })
  return [...found.values()]
}

/** Whether a fact can still be read in a text, as the instrument decides it. */
export function visible({ text: fact, wholeStart, wholeEnd }: Fact, text: string): boolean {
  for (let from = 0; ;) {
    const at = text.indexOf(fact, from)
    if (at < 0) return false
    if (!(wholeStart && joined(text, at)) && !(wholeEnd && joined(text, at + fact.length))) return true
    from = at + 1
  }
}

const WORDS = /[a-z0-9_]*[a-z0-9][a-z0-9_]*/g

const wordsOf = (line: string): Set<string> =>
  new Set(
    line
      .replace(/<[^>]*>/g, ' ')
      .replace(/\]\([^)]*\)/g, ']')
      .replace(/&[a-z#0-9]+;/gi, ' ')
      .toLowerCase()
      .match(WORDS)
      ?.filter((word) => word.length > 1),
  )

const NUMBERED = /^\s*(\d+):\s?(.*)$/

type Line = { trimmed: string; words: Set<string> }

const prepared = (line: string): Line => ({ trimmed: line.trim(), words: wordsOf(line) })

/** How surely a line of the shorter text comes from a line of the longer one; 0 when it does not. */
function likeness(out: Line, before: Line): number {
  if (out.trimmed === before.trimmed) return 3
  if (out.words.size === 0) return 0
  let common = 0
  for (const word of out.words) if (before.words.has(word)) common++
  const cover = common / out.words.size
  return cover >= 0.5 ? cover : 0
}

function scoresOf(out: string, befores: Line[]): (row: number) => number {
  const numbered = NUMBERED.exec(out)
  const at = numbered ? Number(numbered[1]) - 1 : -1
  const rest = numbered?.[2]?.trim() ?? ''
  if (rest && befores[at]?.trimmed.startsWith(rest)) return (row) => (row === at ? 4 : 0)
  const mine = prepared(out)
  return (row) => likeness(mine, befores[row]!)
}

/** For each line of the shorter text the line of the longer one it comes from, in order and never twice. */
export function match(befores: string[], outs: string[]): (number | undefined)[] {
  const rows = befores.map(prepared)
  const width = befores.length + 1
  const best = new Float64Array((outs.length + 1) * width)
  const taken = new Uint8Array((outs.length + 1) * width)
  outs.forEach((out, index) => {
    const score = scoresOf(out, rows)
    const above = index * width
    const here = above + width
    for (let row = 0; row < befores.length; row++) {
      const skip = Math.max(best[above + row + 1]!, best[here + row]!)
      const own = score(row)
      const use = own > 0 ? best[above + row]! + own : -1
      best[here + row + 1] = Math.max(skip, use)
      taken[here + row + 1] = use > skip ? 1 : 0
    }
  })
  const out: (number | undefined)[] = Array.from({ length: outs.length })
  let row = befores.length
  let index = outs.length
  while (index > 0 && row > 0) {
    if (taken[index * width + row]) {
      out[index - 1] = row - 1
      index--
      row--
    } else if (best[index * width + row - 1]! >= best[(index - 1) * width + row]!) row--
    else index--
  }
  return out
}

/** A place in the lens: the line without the tool, the line of the tool at the same height, or both. */
export type Place = { was?: number; now?: number }

/** Sets every line of both texts into one column: a kept line beside its source, a new one between them. */
export function align(befores: string[], outs: string[]): Place[] {
  const from = match(befores, outs)
  const at: { position: number; now: number }[] = []
  let previous = -1
  let index = 0
  while (index < outs.length) {
    const row = from[index]
    if (row !== undefined) {
      at.push({ position: row, now: index })
      previous = row
      index++
      continue
    }
    let end = index
    while (end < outs.length && from[end] === undefined) end++
    const next = from[end] ?? befores.length
    const count = end - index
    const free = next - previous - 1
    const start = previous < 0 ? Math.max(0, next - count) : previous + 1
    for (let step = 0; step < count; step++) {
      const fits = previous < 0 ? step >= count - Math.min(count, free) : step < free
      const position = fits
        ? previous < 0
          ? start + step - Math.max(0, count - free)
          : start + step
        : previous < 0
          ? -1 + (step + 1) / (count + 1)
          : next - 1 + (step + 1) / (count + 1)
      at.push({ position, now: index + step })
    }
    index = end
  }
  const places = new Map<number, Place>(befores.map((_, was) => [was, { was }]))
  for (const { position, now } of at) {
    const place = places.get(position)
    if (place) place.now = now
    else places.set(position, { now })
  }
  return [...places.entries()].toSorted(([a], [b]) => a - b).map(([, place]) => place)
}

const DENSE = 4

/**
 * Which places fit in `rows` rows, in order. A short text is drawn whole. A long one shows one stretch from
 * its first fact when the shorter text is dense there, else every kept line first and then the lost ones.
 */
export function cut(
  places: Place[],
  { rows, from, lost }: { rows: number; from: number; lost: (place: Place) => boolean },
): number[] {
  const all = places.map((_, at) => at)
  if (places.length <= rows) return all
  const start = Math.max(1, places.findIndex((place) => place.was === from) - 1)
  const after = all.slice(start)
  const room = rows - 2
  const dense = after.slice(0, room).filter((at) => places[at]!.now !== undefined).length >= DENSE
  const first = dense
    ? after
    : [
        ...all.filter((at) => places[at]!.now !== undefined),
        ...after.filter((at) => lost(places[at]!)),
        ...after,
      ]
  return [...new Set([0, ...first])].slice(0, rows - 1).toSorted((a, b) => a - b)
}
