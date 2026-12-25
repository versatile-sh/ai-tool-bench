import { shortened } from '../../../src/data/excerpt.ts'
import type { Segment } from '../../../src/data/facts.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Line, Page } from '../before-after-pages.ts'

/** One recorded text without and with the tool, ready to be drawn, with what its two badges say. */
export type Recorded = {
  key: string
  label: string
  command?: string
  page: Page
  change: number
  tone: Tone
  /** How many of how many are kept, or lost, and what they are called. */
  facts?: { count: number; of: number; lost: boolean; noun: Words; said?: Words }
  href?: string
}

/** The rows a side may take, at the width of a narrow column, so that both sides together stay about one screen. */
export const ROWS = 12
/** A text that is only this much longer than its side is shown whole, so that nothing hides in its last lines. */
const SPARE = 6
const COLUMNS = 48
const LINE = 384

/** The commands a reader knows best, in the order in which their example is taken. */
const KNOWN = ['git status', 'git diff', 'git log', 'ls', 'grep', 'find']

export const rankOf = (label: string): number => {
  const at = KNOWN.indexOf(label)
  return at < 0 ? KNOWN.length : at
}

/** What a recorded command asks, without the steps that only prepare its folder and variables. */
export const askedBy = (command: string): string =>
  command
    .split(/\s+&&\s+/)
    .at(-1)!
    .replace(/\b([0-9a-f]{7})[0-9a-f]{33}\b/g, '$1')
    .trim()

/** The program a command runs, with its subcommand for git. */
export function headOf(command: string): string {
  const [program = '', sub] = command.trim().split(/\s+/)
  return program === 'git' && sub ? `${program} ${sub}` : program
}

/** The last name of what a job ran on, without the comment behind a command. */
export const fileOf = (job: string): string =>
  job
    .replace(/\s+#.*$/, '')
    .trim()
    .split(/\s+/)
    .at(-1)!
    .split('/')
    .findLast(Boolean) ?? job

/** How far a text is from the length that reads at a glance, in steps: none inside it. */
export const misfit = (characters: number): number => {
  if (characters < 300) return Math.ceil((300 - characters) / 100)
  return characters > 2500 ? Math.min(20, Math.ceil((characters - 2500) / 1000)) : 0
}

const textOf = (line: Segment[]): string => line.map(({ text }) => text).join('')

const wrapped = (characters: number): number => Math.max(1, Math.ceil(characters / COLUMNS))

/** The rows a text takes in a column, so that a long line counts as the lines it wraps into. */
export const rowsOf = (lines: Line[]): number =>
  lines.reduce((sum, { runs }) => sum + wrapped(runs.reduce((n, { text }) => n + text.length, 0)), 0)

/** Where both sides start: at the title of a web page, so that both show the same part of it. */
export function titlesOf(left: Segment[][], right: Segment[][]): [number, number] {
  const page = left.findIndex((line) => /<h1[\s>]/.test(textOf(line)))
  const plain = right.findIndex((line) => textOf(line).startsWith('# '))
  return page > 0 && plain >= 0 ? [page, plain] : [0, 0]
}

const GAP: Line = { is: 'code', runs: [{ text: '…' }] }

/** A few lines of one side from `from` on, long ones cut, with what `arm` no longer has marked. */
export function shownLines(all: Segment[][], from: number, arm?: string): Line[] {
  const lines: Line[] = []
  const whole = all.slice(from).reduce((sum, line) => sum + wrapped(textOf(line).length), 0)
  const room = whole <= ROWS + SPARE ? ROWS + SPARE : ROWS
  let rows = 0
  let at = from
  for (; at < all.length && rows < room; at++) {
    const cut = shortened(all[at]!, Math.min(LINE, (room - rows) * COLUMNS))
    lines.push({
      is: 'code',
      runs: cut.map((piece) =>
        arm !== undefined && piece.lost?.includes(arm)
          ? { text: piece.text, over: true }
          : { text: piece.text },
      ),
    })
    rows += wrapped(textOf(cut).length)
  }
  while (lines.length > 0 && lines.at(-1)!.runs.every(({ text }) => text.trim() === '')) lines.pop()
  const more = all.slice(at).some((line) => textOf(line).trim() !== '')
  return [...(from > 0 ? [GAP] : []), ...lines, ...(more ? [GAP] : [])]
}

/** The first line with something that `arm` lost, or -1. */
export const firstLost = (all: Segment[][], arm: string): number =>
  all.findIndex((line) => line.some((piece) => piece.lost?.includes(arm)))
