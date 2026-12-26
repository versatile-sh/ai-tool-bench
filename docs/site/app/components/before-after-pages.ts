/** A piece of a line; `over` marks a word that the judge counts as overused. */
export type Run = { text: string; over?: true; code?: true }

export type Line = { runs: Run[]; is?: 'head' | 'code'; lang?: string }

/** The part of a page between two places that did not change, or such a place itself. */
export type Stretch =
  | { kind: 'changed'; before: Line[]; after: Line[] }
  | { kind: 'same'; lines: Line[] }
  | { kind: 'gap' }

export type Page = { file: string; stretches: Stretch[] }

/** What the judge looks for in a text: the words of its list, and sentences of people, which it leaves alone. */
export type Wanted = { words: Set<string>; quotes: string[] }

const HUNK = /^@@ -(\d+)(?:,\d+)? \+\d+(?:,\d+)? @@/
const FENCE = /^\s*(?:```|~~~)/
const HEAD = /^\s{0,3}#{1,6}\s+/
const CODE = /\.(?:[cm]?[jt]sx?|json|toml|ya?ml|css|html|sh|mod|sum)$/
const TEST = /(?:^|\/)tests?\/|[._]test\.\w+$/
const SOURCE = /\.(?:go|[cm]?[jt]sx?)$/
const PROSE = /\.(?:md|txt)$/
const QUIET = /`[^`]+`|(?<=\])\([^)]*\)|https?:\/\/[^\s)>]+|<[^>\n]+>/g
const WORD = /\p{L}+(?:\d[\p{L}\d]*|(?:['’]\p{L}+)*)/gu

const blank = (text: string, pattern: RegExp): string =>
  text.replace(pattern, (found) => ' '.repeat(found.length))

/** A pattern for a sentence somebody said, whatever stands between its words. */
const saidAs = (quote: string): RegExp =>
  new RegExp((quote.match(/[\p{L}\d]+/gu) ?? []).join('[^\\p{L}\\d]+'), 'giu')

/** Cuts a line at the words that the judge counts. */
export function marked(text: string, { words, quotes }: Wanted, from = 0): Run[] {
  if (words.size === 0) return [{ text }]
  const read = quotes.reduce(
    (line, quote) => blank(line, saidAs(quote)),
    blank(' '.repeat(from) + text.slice(from), QUIET),
  )
  const runs: Run[] = []
  let at = 0
  for (const { 0: word, index } of read.matchAll(WORD)) {
    if (!words.has(word.toLowerCase())) continue
    if (index > at) runs.push({ text: text.slice(at, index) })
    at = index + word.length
    runs.push({ text: text.slice(index, at), over: true })
  }
  if (at < text.length || runs.length === 0) runs.push({ text: text.slice(at) })
  return runs
}

type Reader = { start: (lines: string[]) => void; line: (text: string) => Line }

/**
 * Reads the lines of one side in their order; what stands between two fences is code. After a gap nobody sees whether
 * a fence is open: a first fence that names no language closes one.
 */
function reader(file: string, wanted: Wanted): Reader {
  const go = file.endsWith('.go')
  let fenced = false
  return {
    start(lines) {
      fenced = lines.find((text) => FENCE.test(text))?.trim().length === 3
    },
    line(text) {
      if (go) {
        const from = text.indexOf('//')
        return { runs: from < 0 ? [{ text }] : marked(text, wanted, from), is: 'code' }
      }
      if (CODE.test(file)) return { runs: [{ text }], is: 'code' }
      const fence = FENCE.test(text)
      if (fence) fenced = !fenced
      if (fence || fenced) return { runs: [{ text }], is: 'code' }
      const head = HEAD.exec(text)?.[0]
      return head
        ? { runs: marked(text.slice(head.length), wanted), is: 'head' }
        : { runs: marked(text, wanted) }
    },
  }
}

const isBlank = ({ runs }: Line): boolean => runs.every(({ text }) => text.trim() === '')

function pageOf(source: string, wanted: Wanted): Page | undefined {
  const lines = source.split('\n')
  const file = /^(?:\+\+\+ b|--- a)\/(.+)$/m.exec(
    lines.filter((line) => /^(?:\+\+\+|---) /.test(line)).join('\n'),
  )?.[1]
  const start = lines.findIndex((line) => HUNK.test(line))
  if (!file || start < 0) return undefined
  const [before, after] = [reader(file, wanted), reader(file, wanted)]
  const stretches: Stretch[] = []
  const last = (): Stretch | undefined => stretches.at(-1)
  for (const [index, line] of lines.entries()) {
    if (index < start) continue
    const hunk = HUNK.exec(line)
    const [sign, text] = [line.charAt(0), line.slice(1)]
    if (hunk) {
      if (stretches.length === 0 && Number(hunk[1]) <= 1) continue
      stretches.push({ kind: 'gap' })
      const next = lines.findIndex((one, at) => at > index && HUNK.test(one))
      const inside = lines.slice(index + 1, next < 0 ? undefined : next)
      before.start(inside.flatMap((one) => (one.startsWith('+') ? [] : one.slice(1))))
      after.start(inside.flatMap((one) => (one.startsWith('-') ? [] : one.slice(1))))
    } else if (sign === '-' || sign === '+') {
      const known = last()
      const open = known?.kind === 'changed' && !(sign === '-' && known.after.length > 0) ? known : undefined
      const into = open ?? { kind: 'changed' as const, before: [], after: [] }
      if (!open) stretches.push(into)
      const side = sign === '-' ? into.before : into.after
      side.push((sign === '-' ? before : after).line(text))
    } else if (sign === ' ') {
      const known = last()
      const same = known?.kind === 'same' ? known : { kind: 'same' as const, lines: [] }
      if (same !== known) stretches.push(same)
      same.lines.push(before.line(text))
      after.line(text)
    }
  }
  return { file, stretches: stretches.flatMap(trimmed) }
}

/** Empty lines around a stretch are the distance to the next one, so they are not drawn. */
const inner = (lines: Line[]): Line[] => {
  const first = lines.findIndex((line) => !isBlank(line))
  return first < 0 ? [] : lines.slice(first, lines.findLastIndex((line) => !isBlank(line)) + 1)
}

function trimmed(stretch: Stretch): Stretch[] {
  if (stretch.kind === 'gap') return [stretch]
  if (stretch.kind === 'same') {
    const lines = inner(stretch.lines)
    return lines.length > 0 ? [{ kind: 'same', lines }] : []
  }
  const [before, after] = [inner(stretch.before), inner(stretch.after)]
  return before.length + after.length > 0 ? [{ kind: 'changed', before, after }] : []
}

/** The pages that a published change holds, old and new side by side, with the overused words marked in both. */
export const pagesOf = (diff: string, wanted: Wanted): Page[] =>
  diff
    .split(/^diff --git .*$/m)
    .slice(1)
    .flatMap((part) => pageOf(part, wanted) ?? [])

const overIn = (lines: Line[]): number =>
  lines.reduce((sum, { runs }) => sum + runs.filter(({ over }) => over).length, 0)

/** How many overused words a page shows, before and after. */
export function countOver({ stretches }: Page): [before: number, after: number] {
  return stretches.reduce<[number, number]>(
    ([before, after], stretch) => {
      if (stretch.kind === 'gap') return [before, after]
      return stretch.kind === 'same'
        ? [before + overIn(stretch.lines), after + overIn(stretch.lines)]
        : [before + overIn(stretch.before), after + overIn(stretch.after)]
    },
    [0, 0],
  )
}

const changedIn = ({ stretches }: Page): number =>
  stretches.reduce(
    (sum, one) => (one.kind === 'changed' ? sum + one.before.length + one.after.length : sum),
    0,
  )

const isNew = ({ stretches }: Page): boolean =>
  stretches.every((one) => one.kind === 'changed' && one.before.length === 0)

function rankOf(page: Page): number {
  const { file } = page
  if (PROSE.test(file)) return 4
  if (TEST.test(file)) return 3
  if (!SOURCE.test(file)) return 2
  return isNew(page) ? 1 : 0
}

/** The files of a program in the order of a reader: code that was there and changed the most, new code, tests, documents. */
export const codeFirst = (pages: Page[]): Page[] =>
  pages.toSorted((a, b) => rankOf(a) - rankOf(b) || changedIn(b) - changedIn(a))
