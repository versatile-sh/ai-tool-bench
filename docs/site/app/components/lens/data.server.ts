import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'smol-toml'
import type { Segment } from '../../../src/data/facts.ts'
import type { Item } from '../../../src/data/model.ts'
import { testPath } from '../../../src/data/paths.ts'
import { caseOf, dataVersion, readEvidence } from '../../../src/data/store.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { suiteById, type Suite } from '../../../src/suites.ts'
import { languageFor, paint, type Language } from '../../figures/paint.server.ts'
import type { Painted } from '../../figures/painted.ts'
import { align, cut, factsOf, visible, type Fact, type Place } from './text.ts'

/** Why the tool shows nothing where a line was: it is gone, or still said elsewhere or only decoration. */
export type Cut = 'gone' | 'moved'

/**
 * One row of the lens: a line of each text at one height, with the lines left out above it. `chars` and
 * `facts` are what the row and those lines add without the tool and with it.
 */
export type LensRow = {
  line?: number
  was?: Painted
  now?: Painted
  cut?: Cut
  skipped?: number
  chars: [number, number]
  facts: [number, number]
}

/** Everything the lens shows of one example of one test, without the tool and with it. */
export type LensExample = {
  tool: string
  test: string
  href: string
  testHref: string
  raw: [string, string]
  commands: [Painted, Painted]
  rows: LensRow[]
  lines: [number, number]
  characters: [number, number]
  tokens: [number, number]
  facts?: { wanted: number; kept: number; list: { text: string; row: number; lost: boolean }[] }
  items: number
}

/** Which example to show; without `item`, the one that the case file names, or else the first. */
export type LensInput = { suite?: string; test: string; tool: string; item?: string }

const ROWS = 18
const LONGEST = 160
const LOST_ARM = 'tool'

/** Where a line holds facts that the tool lost. */
function lostOf(line: string, facts: Fact[]): [from: number, to: number][] {
  const spans = facts.flatMap((fact) => {
    const found: [number, number][] = []
    for (let at = line.indexOf(fact.text); at >= 0; at = line.indexOf(fact.text, at + 1))
      if (visible(fact, line.slice(Math.max(0, at - 1), at + fact.text.length + 1)))
        found.push([at, at + fact.text.length])
    return found
  })
  return spans.toSorted((a, b) => a[0] - b[0])
}

/** The line in its colours, with what was lost marked over them. A very long line is cut. */
function inked(line: string, language: Language, lost: Fact[] = []): Painted {
  const text = line.length > LONGEST ? `${line.slice(0, LONGEST)}…` : line
  const segments: Segment[] = []
  let at = 0
  for (const [from, to] of lostOf(text, lost)) {
    if (from < at) continue
    segments.push({ text: text.slice(at, from) }, { text: text.slice(from, to), lost: [LOST_ARM] })
    at = to
  }
  segments.push({ text: text.slice(at) })
  return paint(segments, language, LOST_ARM)
}

/** The words of a line, without markup, the marks of markdown, the kind of quote or the spacing. */
const plain = (text: string): string =>
  text
    .replaceAll(/<[^<>]*>|&[#\w]+;/g, ' ')
    .replaceAll(/\]\([^)]*\)/g, ' ')
    .replaceAll(/[`*_[\]]/g, '')
    .replaceAll('"', "'")
    .replaceAll(/\s+/g, ' ')
    .trim()

/** A blank, a bare marker or a banner ruled on both sides: nothing that could be missed. */
const DECORATION = /^(?:[^\p{L}\p{N}<]*(?:E[^\p{L}\p{N}<]*)?|\s*([-=_*~])\1{3,}.*\1{3,}\s*)$/u

const cutOf = (line: string, kept: string): Cut => {
  if (DECORATION.test(line)) return 'moved'
  const words = plain(line)
  return words.length >= 6 && kept.includes(words) ? 'moved' : 'gone'
}

type CaseFile = {
  harness?: { example?: string }
  items?: { id?: string; facts?: string | Record<string, string> }[]
}

function patternsOf(suite: Suite, test: string): { example?: string; facts: (id: string) => string[] } {
  const path = join(dataRoot(), suite.cases, test, 'case.toml')
  if (!existsSync(path)) return { facts: () => [] }
  const file = parse(readFileSync(path, 'utf8')) as CaseFile
  return {
    example: file.harness?.example,
    facts: (id) => {
      const found = file.items?.find((item) => item.id === id)?.facts
      return found === undefined ? [] : typeof found === 'string' ? [found] : Object.values(found)
    },
  }
}

const textOf = (suite: Suite, test: string, item: Item, arm: string): string | undefined => {
  const parts = item.texts[arm]?.map((ref) =>
    ref.file === undefined ? undefined : readEvidence(suite, test, ref.file),
  )
  return parts?.length && parts.every((part) => part !== undefined)
    ? parts.join('\n').replace(/\r\n?/g, '\n').replaceAll('\0', '')
    : undefined
}

const long = (text: string): number => Array.from(text).length

type Line = { text: string; size: number }

/** The lines of a text that are not blank, each holding the size of the blank ones before it. */
function solid(lines: string[]): Line[] {
  let carried = 0
  return lines.flatMap((text) => {
    const size = long(text) + 1
    if (text.trim() === '') {
      carried += size
      return []
    }
    const out = { text, size: size + carried }
    carried = 0
    return [out]
  })
}

const sum = (values: number[]): number => values.reduce((total, value) => total + value, 0)

type Texts = {
  places: Place[]
  befores: string[]
  outs: Line[]
  languages: [Language, Language]
  facts: (Fact & { lost: boolean })[]
  cuts: Cut[]
}

/** The rows of the shown places; each takes over the sizes and facts of the places left out before it. */
function rowsOf(
  shown: number[],
  { places, befores, outs, languages, facts, cuts }: Texts,
): { rows: LensRow[]; at: number[] } {
  const lost = facts.filter((fact) => fact.lost)
  const at: number[] = []
  const ends = [...shown, places.length]
  const rows = ends.flatMap((end, index): LensRow[] => {
    const begin = index === 0 ? 0 : ends[index - 1]! + 1
    const held = places.slice(begin, end + 1)
    if (held.length === 0) return []
    const was = held.flatMap((place) => (place.was === undefined ? [] : [place.was]))
    const here = facts.filter((fact) => was.includes(fact.line))
    for (const fact of here) at[fact.line] = index
    const row: LensRow = {
      chars: [
        sum(was.map((line) => long(befores[line]!) + 1)),
        sum(held.map((place) => (place.now === undefined ? 0 : outs[place.now]!.size))),
      ],
      facts: [here.length, here.filter((fact) => !fact.lost).length],
    }
    const skipped = places.slice(begin, end).flatMap((place) => (place.was === undefined ? [] : [place.was]))
    if (skipped.length > 0) row.skipped = skipped.length
    const place = places[end]
    if (place?.was !== undefined) {
      row.line = place.was + 1
      row.was = inked(befores[place.was]!, languages[0], lost)
    }
    if (place?.now !== undefined) row.now = inked(outs[place.now]!.text, languages[1])
    else {
      const under = place?.was === undefined ? skipped : [place.was]
      const gone = under.filter((line) => cuts[line] === 'gone').length
      row.cut = gone * 2 > under.length ? 'gone' : 'moved'
    }
    return [row]
  })
  return { rows, at }
}

/** Makes the column of characters end on the size of the whole text. */
function settle(rows: LensRow[], side: 0 | 1, whole: number): void {
  const last = rows.findLast((row) => row.chars[side] > 0)
  if (last) last.chars[side] += whole - sum(rows.map((row) => row.chars[side]))
}

/** The command an agent gives, without the setting up that the test does around it. */
const commandOf = (command: string): string =>
  (command.split(' && ').at(-1) ?? command).replace(/^\$\w+\/(?:[\w.-]+\/)*/, '')

/** The grammar of each side; a page turned into plain text is read as markdown. */
function languagesOf(commands: [string, string], after: string): [Language, Language] {
  const before = languageFor(commands[0])
  return [before, before === 'html' && !/<[a-z][^>]*>/i.test(after) ? 'markdown' : before]
}

function read({ suite: id = 'ai', test, tool, item: asked }: LensInput): LensExample | undefined {
  const suite = suiteById(id)
  const entry = suite && caseOf(suite, test, tool)
  if (!suite || !entry) return undefined
  const file = patternsOf(suite, test)
  const item =
    entry.items.find((one) => one.id === (asked ?? file.example)) ?? (asked ? undefined : entry.items[0])
  const { arm, against } = entry.comparisons[0] ?? {}
  if (!item || !arm || !against) return undefined
  const before = textOf(suite, test, item, against)
  const after = textOf(suite, test, item, arm)
  if (before === undefined || after === undefined) return undefined

  const befores = before.replace(/\n$/, '').split('\n')
  const outs = solid(after.replace(/\n$/, '').split('\n'))
  const found = file.facts(item.id).flatMap((pattern) => factsOf(pattern, before))
  const marked = found.map((fact) => Object.assign(fact, { lost: !visible(fact, after) }))
  const kept = marked.filter((fact) => !fact.lost).length
  const agrees = item.facts?.wanted === marked.length && item.facts.arms[arm] === kept
  const facts = agrees ? marked : []
  const lostLines = new Set(facts.filter((fact) => fact.lost).map((fact) => fact.line))
  const saidAfter = plain(after)
  const commands: [string, string] = [
    commandOf(item.commands[against] ?? ''),
    commandOf(item.commands[arm] ?? ''),
  ]

  const places: Place[] = align(
    befores,
    outs.map((line) => line.text),
  )
  const shown = cut(places, {
    rows: ROWS,
    from: Math.min(...facts.map((fact) => fact.line), befores.length),
    lost: (place) => place.was !== undefined && lostLines.has(place.was),
  })
  const { rows, at } = rowsOf(shown, {
    places,
    befores,
    outs,
    facts,
    languages: languagesOf(commands, after),
    cuts: befores.map((line) => cutOf(line, saidAfter)),
  })
  const characters: [number, number] = [long(before), long(after)]
  settle(rows, 0, characters[0])
  settle(rows, 1, characters[1])

  const page = `/${suite.id}/${tool}/${test}/${item.slug}`
  return {
    tool,
    test,
    href: page,
    testHref: testPath(suite.id, tool, test),
    raw: [`${page}/raw/${against}`, `${page}/raw/${arm}`],
    commands: [paint(commands[0], 'shell'), paint(commands[1], 'shell')],
    rows,
    lines: [befores.length, after.replace(/\n$/, '').split('\n').length],
    characters,
    tokens: [item.metrics['tokens']?.[against] ?? 0, item.metrics['tokens']?.[arm] ?? 0],
    facts: agrees
      ? {
          wanted: marked.length,
          kept,
          list: marked.map(({ text, line, lost }) => ({ text, row: at[line]!, lost })),
        }
      : undefined,
    items: entry.items.length,
  }
}

/** The lens of one row of a test that no AI answered, where it shows the same side that the row does. */
export function lensOfRow(
  { suite, tool, test }: { suite: string; tool: string; test: string },
  slug: string,
  arm: string,
): LensExample | undefined {
  const found = suiteById(suite)
  const entry = found && caseOf(found, test, tool)
  const item = entry?.items.find((one) => one.slug === slug)
  if (!entry || !item || entry.comparisons[0]?.arm !== arm) return undefined
  const model = entry.harness.model
  return model && model !== 'none' ? undefined : lensExample({ suite, tool, test, item: item.id })
}

const known = new Map<string, LensExample | undefined>()
let version = ''

/** The loader of the lens: one example of one test, read from the result files and kept while they stay. */
export function lensExample(input: LensInput): LensExample | undefined {
  if (version !== dataVersion()) {
    version = dataVersion()
    known.clear()
  }
  const key = [input.suite ?? 'ai', input.tool, input.test, input.item ?? ''].join('/')
  if (!known.has(key)) known.set(key, read(input))
  return known.get(key)
}
