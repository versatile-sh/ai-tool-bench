import { COST } from '../../../src/data/choices.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { CALLS, TABLE, TABLE_AT, type Call, type Right } from '../../../src/data/select-calls.server.ts'
import type { Standing } from '../../../src/data/select.ts'
import { evalOf } from '../../../src/data/evals.server.ts'
import type { Words } from '../../../src/data/status.ts'
import { dataVersion } from '../../../src/data/store.server.ts'
import type { Toned } from '../../../src/data/tone.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { decidedBy } from '../best/badges.ts'
import { best, choiceRows, type Row } from '../best/data.server.ts'
import { jobWords, lossBadge, QUESTIONS, wayWords } from '../best/words.ts'
import { displayTool } from '../bench.tsx'
import { capital, share } from '../score/words.ts'
import { ORDER, PASTED, type Counts } from './words.ts'

/** The change of a call in a few words: its number and what it is of. */
export type Brief = { number: Words; of: Words }

/** One call of our own program: its state and the reason from the program's table, the numbers from the benchmark. */
export type CallRow = {
  id: string
  name: Words
  /** What a person is doing where it helps. */
  category?: Words
  /** Set for a flavour that we made. */
  ours?: boolean
  /** The command that it stands in for; a pasted text, a question and the start of a session have none. */
  typed?: Words
  /** Where it goes: the tool, or the shorter way of typing it. */
  to: Words
  tool?: string
  standing: Standing
  /** Why it stands there: the question that decided, by its name in the rule, a few words and a sentence. */
  reason: string
  no: Words
  said: Words
  brief?: Brief
  /** What the benchmark says about it, with its numbers. */
  why: Words
  /** What is gone from the text, and the same in one short line; nothing where nobody counted it. */
  lost?: Words
  loses?: Words
  /** True when the number is of the price of whole jobs, and not of the text that Claude reads. */
  priced?: boolean
  toned: Toned
  /** How many whole jobs were right with it and without it. */
  right?: Right
  test?: { name: Words; href: string }
  job?: string
  /** How many questions got a yes before the first no, and the change; both for the order. */
  passed: number
  change: number
}

/** A call for a text that a person pastes. */
export type PastedRow = CallRow & {
  /** What is pasted, as its own name and inside a sentence. */
  text: Words
  inside: Words
  /** The simpler way that this one does not beat. */
  behind?: Words
}

/** One command with the ways that our tool knows for it, each tool once, the one that came furthest first. */
export type Example = { id: string; typed: Words; rows: CallRow[] }

export type Select = {
  counts: Counts
  /** Every call: what is on first, then what asks, what waits and what is off. */
  rows: CallRow[]
  /** What a person is doing where a call helps, in the order of the program's table; none while the table has no kinds. */
  kinds: Words[]
  /** Those for a text that a person pastes, in the same order. */
  pasted: PastedRow[]
  examples: Example[]
  /** How many questions one call has to pass. */
  questions: number
  /** The most that all shorter ways without a loss can take off the price of a usual job, in per cent. */
  most?: number
  /** Where everybody can read the table of the program that this is made from, and the day of its newest recording. */
  tableAt?: string
  recorded?: Words
}

const WHOLE: Words = { en: 'The whole test', 'pt-br': 'O teste inteiro' }

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })
const same = (text: string): Words => both(() => text)

const typedOf = ({ typed, ending }: Call): Words | undefined => {
  if (typed === undefined) return undefined
  return ending === undefined
    ? same(typed)
    : { en: `${typed} file${ending}`, 'pt-br': `${typed} arquivo${ending}` }
}

/** The change that the benchmark found; of the one kind of example that the call is about, where there is one. */
function briefOf({ change, choice: { named, metric = '' }, parts }: Row, kind?: string): Brief | undefined {
  const own = parts.find(({ part }) => part.name === kind)?.part.typical
  const by = own ?? named?.change ?? change
  if (by === undefined || isSlight(by)) return undefined
  const number = both((language) => share(language, by))
  return { number, of: wayWords(named ? COST : metric, by) }
}

const NOTHING_LOST: Words = { en: 'nothing is lost', 'pt-br': 'nada se perde' }

/** What the text loses in one short line: the first of the named things, or how many of the facts. */
function losesOf({ lost, choice: { named } }: Row): Words | undefined {
  if (named) return both((language) => lossBadge(language, named.parts))
  if (lost?.en === 'nothing') return NOTHING_LOST
  return lost && { en: `loses ${lost.en}`, 'pt-br': `perde ${lost['pt-br']}` }
}

/** The sentence of the program, and after it that of the benchmark where the two do not decide by the same thing. */
const whyOf = ({ reason, said, kind }: Call, row: Row | undefined): Words =>
  both((language) => {
    const own = `${capital(said[language])}.`
    if (!row) return own
    if (kind) return `${own} ${WHOLE[language]}: ${row.why[language]}`
    return row.choice.reason === reason ? row.why[language] : `${own} ${row.why[language]}`
  })

/** The test that a call names; one that is judged by no choice of the benchmark still has its page. */
function testOf({ test }: Call, row: Row | undefined): CallRow['test'] {
  if (row?.test) return { name: row.test.name, href: row.test.href }
  const found = test === undefined ? undefined : evalOf(test)
  return found && { name: found.name, href: found.page }
}

function rowOf(call: Call, row: Row | undefined): CallRow | PastedRow {
  const { id, name, category, ours, tool, plain, standing, reason, said, no, counted, kind, right } = call
  const job = row?.choice.job
  /** A call that waits without a number was measured in another way than the one that the program would use. */
  const measured = standing !== 'waits' || counted
  const found: CallRow = {
    id,
    name,
    category,
    ours,
    typed: typedOf(call),
    to: row?.way ?? (tool || plain ? same(plain ?? displayTool(tool ?? '')) : name),
    tool,
    standing,
    reason,
    no: no ?? QUESTIONS[reason]?.no ?? both((language) => capital(said[language])),
    said,
    brief: row && measured ? briefOf(row, kind) : undefined,
    why: whyOf(call, row),
    lost: row?.lost,
    loses: row && losesOf(row),
    priced: row && decidedBy(row).metric === COST,
    toned: row?.toned ?? { tone: 'none', catch: false },
    right,
    test: testOf(call, row),
    job,
    passed: row?.passed ?? 0,
    change: row?.choice.named?.change ?? row?.change ?? 0,
  }
  if (!call.pasted) return found
  const words = PASTED[job ?? '']
  return Object.assign(found, {
    text: words?.name ?? name,
    inside: words?.inside ?? name,
    behind: row?.behind,
  })
}

export const isPasted = (row: CallRow | PastedRow): row is PastedRow => 'text' in row

/** What came furthest first, a pasted text before a command, and with a tie what saves more. */
const further = (a: CallRow, b: CallRow): number =>
  ORDER.indexOf(a.standing) - ORDER.indexOf(b.standing) ||
  Number(isPasted(b)) - Number(isPasted(a)) ||
  b.passed - a.passed ||
  a.change - b.change

/** The members of a list by a name that several of them share, in the order in which the names come. */
export function groupsOf<One>(all: One[], nameOf: (one: One) => string): [name: string, own: One[]][] {
  const groups = new Map<string, One[]>()
  for (const one of all) groups.set(nameOf(one), (groups.get(nameOf(one)) ?? []).concat(one))
  return [...groups]
}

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

/** What our own program does with each of its calls: the state from its own table, the numbers from the benchmark. */
export function selectOf(
  calls: Call[],
  chosen: Map<string, Row>,
): Omit<Select, 'questions' | 'most' | 'tableAt' | 'recorded'> {
  const rows = calls.map((call) => rowOf(call, chosen.get(`${call.test} ${call.side}`))).toSorted(further)
  const kinds = new Map(calls.flatMap(({ category }) => (category ? [[category.en, category] as const] : [])))
  return {
    counts: countsOf(rows),
    rows,
    kinds: [...kinds.values()],
    pasted: rows.filter(isPasted),
    examples: examplesOf(rows),
  }
}

const recordedOn = (day: string): Words => {
  const date = new Date(day)
  const spelled = (locale: string, month: 'long' | '2-digit'): string =>
    date.toLocaleDateString(locale, { day: 'numeric', month, year: 'numeric', timeZone: 'UTC' })
  return { en: spelled('en-GB', 'long'), 'pt-br': spelled('pt-BR', '2-digit') }
}

let known: { version: string; found: Select | undefined } | undefined

/** What our own program calls today, worked out once for each version of the data; nothing before the benchmark has chosen. */
export function select(): Select | undefined {
  const version = dataVersion()
  const { recorded } = TABLE.today
  if (known?.version !== version) {
    const table = best()
    known = {
      version,
      found: table && {
        ...selectOf(CALLS, choiceRows()),
        questions: table.rule.length,
        most: table.limit?.usual.most,
        tableAt: TABLE_AT || undefined,
        recorded: recorded === undefined ? undefined : recordedOn(recorded),
      },
    }
  }
  return known.found
}
