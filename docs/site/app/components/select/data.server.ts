import { isSlight } from '../../../src/data/duel.ts'
import { CALLS, type Call } from '../../../src/data/select.ts'
import type { Words } from '../../../src/data/status.ts'
import { dataVersion } from '../../../src/data/store.server.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Tone, Toned } from '../../../src/data/tone.ts'
import { COST } from '../../../src/data/choices.ts'
import { decidedBy } from '../best/badges.ts'
import { best, choiceRows, type Row } from '../best/data.server.ts'
import { jobWords, QUESTIONS, wayWords } from '../best/words.ts'
import { displayTool } from '../bench.tsx'
import { share } from '../score/words.ts'
import { PASTED, type Counts, type Said, type Standing } from './words.ts'

/** The change of a call in a few words: its number, what it is of, and the colour that the table gives it. */
export type Brief = { number: Words; of: Words; tone?: Tone }

/** One call that our own tool knows, with what the table of the benchmark says about it today. */
export type CallRow = {
  id: string
  /** What a person types; a text for the start of a session has none. */
  typed?: Words
  /** Where the call goes: the tool, or the shorter way of typing it. */
  to: Words
  tool?: string
  setting?: Words
  standing: Standing
  /** The question that decided, by its name in the rule, and what its no is called. */
  reason: string
  no: Words
  brief?: Brief
  why: Words
  /** What is gone from the text; nothing where nobody counted it. */
  lost?: Words
  /** True when the number is of the price of whole jobs, and not of the text that Claude reads. */
  priced?: boolean
  toned: Toned
  test?: { name: Words; href: string }
  job?: string
  /** How many questions got a yes before the first no, and the change; both for the order. */
  passed: number
  change: number
}

/** One text that a person pastes, with what our own tool does with it. */
export type PastedRow = CallRow & {
  /** What is pasted, as its own name and inside a sentence. */
  text: Words
  inside: Words
  /** The simpler way that this one does not beat. */
  behind?: Words
}

/** One command with the ways that our tool knows for it, each tool once, the one that came furthest first. */
export type Example = { id: string; typed: Words; rows: CallRow[] }

/** Calls that are off for the same reason; `who` names them in one line. */
export type Off = { reason: string; no: Words; who: Words; rows: CallRow[] }

export type Select = {
  /** The calls and the pasted texts together. */
  counts: Counts
  /** The calls alone, as the list of commands counts them. */
  commands: Counts
  /** What it does with a text that a person pastes, the one that helps first in front. */
  pasted: PastedRow[]
  /** Every tool that our own tool can call. */
  tools: string[]
  /** How many questions one call has to pass. */
  questions: number
  /** The part of the questions that the calls without the last proof have passed. */
  near?: number
  /** The most that all shorter ways without a loss can take off the price of a usual job, in per cent. */
  most?: number
  on: CallRow[]
  asks: CallRow[]
  waits: CallRow[]
  off: Off[]
  examples: Example[]
}

/** What our own tool does with one tool today, counted in commands. */
export type OfTool = {
  tool: string
  counts: Counts
  /** What a person types for the calls that are not off. */
  typed: Record<Said, Words[]>
  /** How many commands are off for each reason, the most common first and those without a test last. */
  off: { reason: string; no: Words; count: number }[]
  /** True when it only knows texts of this tool for the start of a session. */
  sessions: boolean
  /** What it does with this tool for a text that a person pastes. */
  pasted: PastedRow[]
}

const NO_TEST = 'no-test'
const LAST_PROOF = 'candidate'
const UNTESTED: Record<'no' | 'command' | 'session', Words> = {
  no: { en: 'No test yet', 'pt-br': 'Ainda sem teste' },
  command: { en: 'We did not test this call yet.', 'pt-br': 'Ainda não testamos esta chamada.' },
  session: {
    en: 'Only its text for the start of a session. We did not test that part alone yet.',
    'pt-br': 'Só o texto dela para o começo de uma sessão. Ainda não testamos essa parte sozinha.',
  },
}
const CHEAPER_JOBS: Words = { en: 'cheaper whole jobs', 'pt-br': 'a menos por tarefa inteira' }

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })
const same = (text: string): Words => both(() => text)

const typedOf = ({ typed, ending }: Call): Words | undefined => {
  if (typed === undefined) return undefined
  return ending === undefined
    ? same(typed)
    : { en: `${typed} file${ending}`, 'pt-br': `${typed} arquivo${ending}` }
}

function standingOf(row: Row | undefined): Standing {
  if (!row) return 'off'
  if (row.on) return 'on'
  if (row.named) return 'asks'
  return row.choice.reason === LAST_PROOF ? 'waits' : 'off'
}

function briefOf({ change, choice: { named, metric = '' }, toned }: Row): Brief | undefined {
  const by = named?.change ?? change
  if (by === undefined || isSlight(by)) return undefined
  const number = both((language) => share(language, by))
  return { number, of: named ? CHEAPER_JOBS : wayWords(metric, by), tone: toned.tone }
}

/** One of several texts of a tool for the start of a session is named by its own name; the only one needs none. */
function textOf({ call, tool }: Call, calls: Call[]): Words | undefined {
  const [, name = ''] = call.split('.')
  const several = calls.filter((one) => one.tool === tool && !one.typed).length > 1
  return several && name !== tool ? same(name) : undefined
}

/** What the table says about a call or about a pasted text; without a row nothing was tested, and `unsaid` stands. */
function judgedBy(row: Row | undefined, unsaid: Words) {
  const reason = row?.choice.reason ?? NO_TEST
  return {
    standing: standingOf(row),
    reason,
    no: row ? (QUESTIONS[reason]?.no ?? row.word) : UNTESTED.no,
    brief: row && briefOf(row),
    why: row?.why ?? unsaid,
    lost: row?.lost,
    priced: row && decidedBy(row).metric === COST,
    toned: row?.toned ?? { tone: 'none', catch: false },
    test: row?.test && { name: row.test.name, href: row.test.href },
    job: row?.choice.job,
    passed: row?.passed ?? 0,
    change: row?.choice.named?.change ?? row?.change ?? 0,
  }
}

function rowOf(call: Call, row: Row | undefined, calls: Call[]): CallRow {
  const typed = typedOf(call)
  const setting = typed ? row?.setting : textOf(call, calls)
  return {
    id: call.call,
    typed,
    to: row?.way ?? same(call.plain ?? displayTool(call.tool ?? call.call)),
    tool: call.tool,
    setting: setting?.en ? setting : undefined,
    ...judgedBy(row, UNTESTED[typed ? 'command' : 'session']),
  }
}

function pastedOf(row: Row): PastedRow {
  const { test, side, tool, job = test } = row.choice
  return {
    id: `pasted.${test}.${side}`,
    text: PASTED[job]?.name ?? same(job),
    inside: PASTED[job]?.inside ?? same(job),
    behind: row.behind,
    to: row.way ?? same(displayTool(tool)),
    tool: tool || undefined,
    setting: row.setting.en ? row.setting : undefined,
    ...judgedBy(row, row.why),
  }
}

const ORDER: Standing[] = ['on', 'asks', 'waits', 'off']

/** What came furthest first; with a tie what saves more. */
const further = (a: CallRow, b: CallRow): number =>
  ORDER.indexOf(a.standing) - ORDER.indexOf(b.standing) || b.passed - a.passed || a.change - b.change

/** The members of a list by a name that several of them share, in the order in which the names come. */
function groupsOf<One>(all: One[], nameOf: (one: One) => string): [name: string, own: One[]][] {
  const groups = new Map<string, One[]>()
  for (const one of all) groups.set(nameOf(one), (groups.get(nameOf(one)) ?? []).concat(one))
  return [...groups]
}

/** Each tool once with the commands that it would take over; a shorter way of typing says its command itself. */
const whoIn = (rows: CallRow[], language: LanguageId): string =>
  groupsOf(rows, ({ to }) => to[language])
    .map(([name, own]) => {
      const typed = own.flatMap((row) => (row.tool && row.typed?.[language]) ?? [])
      return typed.length > 0 ? `${name}: ${[...new Set(typed)].join(', ')}` : name
    })
    .join(' · ')

const SHOWN = 6

/** What came out for the ways of a command, as one name: two commands with the same one tell the same story. */
const outcomesOf = ({ rows }: Example): string[] =>
  rows.map(({ standing, reason }) => (standing === 'off' ? reason : standing))

/** The commands of the picture, one for each story: first one that is on, then those with most ways that lose nothing. */
function examplesOf(rows: CallRow[]): Example[] {
  const all = groupsOf(
    rows.filter(({ job, typed }) => job && typed),
    ({ job = '' }) => job,
  ).map(([id, ways]): Example => {
    const known = jobWords(id).typed
    const each = groupsOf(ways, ({ to }) => to.en).flatMap(([, [first]]) => first ?? [])
    return { id, typed: known ? same(known) : (ways[0]?.typed ?? same(id)), rows: each }
  })
  const many = ({ rows: ways }: Example, standing: Standing): number =>
    ways.filter((way) => way.standing === standing).length
  const ahead = (a: Example, b: Example): number =>
    many(b, 'on') - many(a, 'on') || many(b, 'waits') - many(a, 'waits') || many(b, 'asks') - many(a, 'asks')
  const told = new Set<string>()
  return all
    .toSorted(ahead)
    .filter((example) => {
      const story = outcomesOf(example).join(' ')
      return !told.has(story) && told.add(story)
    })
    .slice(0, SHOWN)
}

const countsOf = (all: { standing: Standing }[]): Counts => {
  const of = (standing: Standing): number => all.filter((one) => one.standing === standing).length
  return { all: all.length, on: of('on'), asks: of('asks'), waits: of('waits'), off: of('off') }
}

/** What our own tool does with each of its calls, for a list of calls and what the benchmark chose. */
export function selectOf(
  calls: Call[],
  chosen: Map<string, Row>,
  texts: Row[] = [],
): Omit<Select, 'questions' | 'near' | 'most'> {
  const rows = calls
    .map((call) => rowOf(call, chosen.get(`${call.test} ${call.side}`), calls))
    .toSorted(further)
  const pasted = texts.map(pastedOf).toSorted(further)
  const where = (standing: Standing): CallRow[] => rows.filter((row) => row.standing === standing)
  return {
    counts: countsOf([...rows, ...pasted]),
    commands: countsOf(rows),
    pasted,
    tools: [...new Set(calls.flatMap(({ tool }) => tool ?? []))].toSorted(),
    on: where('on'),
    asks: where('asks'),
    waits: where('waits'),
    off: groupsOf(where('off'), ({ reason }) => reason).map(([reason, own]) => ({
      reason,
      no: own[0]?.no ?? same(reason),
      who: both((language) => whoIn(own, language)),
      rows: own,
    })),
    examples: examplesOf(rows),
  }
}

let known: { version: string; found: Select | undefined } | undefined

/** What our own tool calls today, worked out once for each version of the data; nothing before the benchmark has chosen. */
export function select(): Select | undefined {
  const version = dataVersion()
  if (known?.version !== version) {
    const table = best()
    const found = table && selectOf(CALLS, choiceRows(), table.pasted)
    known = {
      version,
      found: found && {
        ...found,
        questions: table.rule.length,
        near: found.waits[0] && found.waits[0].passed / table.rule.length,
        most: table.limit?.usual.most,
      },
    }
  }
  return known.found
}

/** What our own tool does with one tool, counted by the best way of each command. */
export function ofTool(tool: string, found: Pick<Select, Said | 'off' | 'pasted'>): OfTool {
  const own = [found.on, found.asks, found.waits, ...found.off.map(({ rows }) => rows)]
    .flat()
    .filter((row) => row.tool === tool)
  const commands = groupsOf(own, ({ typed, id }) => typed?.en ?? id).flatMap(([, [first]]) => first ?? [])
  const where = (standing: Standing): CallRow[] => commands.filter((row) => row.standing === standing)
  const typed = (standing: Said): Words[] => where(standing).flatMap((row) => row.typed ?? [])
  return {
    tool,
    counts: countsOf(commands),
    typed: { on: typed('on'), asks: typed('asks'), waits: typed('waits') },
    off: groupsOf(where('off'), ({ no }) => no.en)
      .flatMap(([, rows]) =>
        rows[0] ? [{ reason: rows[0].reason, no: rows[0].no, count: rows.length }] : [],
      )
      .toSorted((a, b) => Number(a.no === UNTESTED.no) - Number(b.no === UNTESTED.no) || b.count - a.count),
    sessions: commands.length > 0 && commands.every((row) => !row.typed),
    pasted: found.pasted.filter((row) => row.tool === tool),
  }
}

/** What our own tool does with one tool today; nothing before the benchmark has chosen. */
export function selectOfTool(tool: string): OfTool | undefined {
  const found = select()
  return found && ofTool(tool, found)
}
