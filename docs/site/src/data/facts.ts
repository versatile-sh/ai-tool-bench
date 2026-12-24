import { occurring } from './contains.ts'

/** A piece of a text. `lost` names the arms in which the fact it holds can no longer be seen. */
export type Segment = { text: string; lost?: string[] }

/** A kind of fact and the pattern that reads it from the original; a case with one pattern leaves the kind empty. */
export type Pattern = [kind: string, pattern: string]

/** One fact of the original, whether it stood there as a whole word at each end, and every place it was read. */
export type Fact = {
  kind: string
  value: string
  wholeStart: boolean
  wholeEnd: boolean
  at: [start: number, end: number][]
}

/** The patterns a case file states for one item: one text, or one for each kind of fact. */
export function patternsOf(declared: unknown): Pattern[] {
  if (typeof declared === 'string') return [['', declared]]
  if (typeof declared !== 'object' || declared === null) return []
  return Object.entries(declared).flatMap(([kind, pattern]): Pattern[] =>
    typeof pattern === 'string' ? [[kind, pattern]] : [],
  )
}

const ENDS_IN_A_WORD = /[\p{L}\p{Nd}_]$/u
const STARTS_A_WORD = /^[\p{L}\p{Nd}_]/u

const inside = (text: string, at: number): boolean =>
  at > 0 &&
  at < text.length &&
  ENDS_IN_A_WORD.test(text.slice(Math.max(0, at - 2), at)) &&
  STARTS_A_WORD.test(text.slice(at, at + 2))

/**
 * The facts of an original, read the way the instrument reads them: line by line, the group of the
 * pattern when it has one, each value once for each kind.
 */
export function findFacts(original: string, patterns: Pattern[]): Fact[] {
  return patterns.flatMap(([kind, pattern]) => {
    const expression = new RegExp(pattern.replaceAll('(?P<', '(?<'), 'gd')
    const facts = new Map<string, Fact>()
    let offset = 0
    for (const line of original.split('\n')) {
      for (const match of line.matchAll(expression)) {
        const range = match.indices?.[match.length > 1 ? 1 : 0]
        if (!range || range[0] === range[1]) continue
        const [from, to] = range
        const value = line.slice(from, to)
        const fact = facts.get(value) ?? { kind, value, wholeStart: true, wholeEnd: true, at: [] }
        fact.wholeStart &&= !inside(line, from)
        fact.wholeEnd &&= !inside(line, to)
        fact.at.push([offset + from, offset + to])
        facts.set(value, fact)
      }
      offset += line.length + 1
    }
    return [...facts.values()]
  })
}

/** The facts that a text no longer shows: not there at all, or only as a part of a longer word. */
export function lostIn(facts: Fact[], text: string): Fact[] {
  const shown = occurring(
    facts.map((fact) => fact.value),
    text,
    (index, end) => {
      const { value, wholeStart, wholeEnd } = facts[index]!
      return !(wholeStart && inside(text, end - value.length)) && !(wholeEnd && inside(text, end))
    },
  )
  return facts.filter((_, index) => !shown.has(index))
}

/** The original cut into pieces, so that each place of a lost fact is marked with the arms that lost it. */
export function segments(original: string, lost: Map<string, Fact[]>): Segment[] {
  const edges: [at: number, arm: string, step: number][] = []
  for (const [arm, facts] of lost)
    for (const { at } of facts) for (const [start, end] of at) edges.push([start, arm, 1], [end, arm, -1])
  const open = new Map([...lost.keys()].map((arm) => [arm, 0]))
  const out: Segment[] = []
  let from = 0
  const cut = (to: number): void => {
    if (to <= from) return
    const arms = [...open].flatMap(([arm, count]) => (count > 0 ? [arm] : []))
    const text = original.slice(from, to)
    out.push(arms.length > 0 ? { text, lost: arms } : { text })
    from = to
  }
  for (const [at, arm, step] of edges.toSorted((a, b) => a[0] - b[0])) {
    cut(at)
    open.set(arm, (open.get(arm) ?? 0) + step)
  }
  cut(original.length)
  return out
}

/** Splits segments at line ends, so that a long text can be drawn line by line. */
export function toLines(pieces: Segment[]): Segment[][] {
  const lines: Segment[][] = [[]]
  for (const piece of pieces) {
    piece.text.split('\n').forEach((part, index) => {
      if (index > 0) lines.push([])
      if (part !== '') lines.at(-1)!.push(piece.lost ? { text: part, lost: piece.lost } : { text: part })
    })
  }
  return lines
}
