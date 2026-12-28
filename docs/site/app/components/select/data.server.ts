import { choiceTable } from '../../../src/data/choices.server.ts'
import { COST, WAITING, type Choice } from '../../../src/data/choices.ts'
import { isSlight } from '../../../src/data/duel.ts'
import {
  CALLS,
  INSTALLED,
  TABLE,
  TABLE_AT,
  type Call,
  type Right,
} from '../../../src/data/select-calls.server.ts'
import { WHYS, type Why } from '../../../src/data/select-names.ts'
import type { Standing } from '../../../src/data/select.ts'
import { evalOf } from '../../../src/data/evals.server.ts'
import type { Words } from '../../../src/data/status.ts'
import { dataVersion } from '../../../src/data/store.server.ts'
import type { Toned } from '../../../src/data/tone.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { decidedBy } from '../best/badges.ts'
import { beatenIn, best, choiceRows, type Dearer, type Row } from '../best/data.server.ts'
import { jobWords, lossBadge, QUESTIONS, WAITS, wayWords } from '../best/words.ts'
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
  /** Set for what the program has, or does by itself, only from its next version on. */
  next?: boolean
  /** Set for a proven way that another one of ours beat in the same test. */
  second?: boolean
  /** The test and the side that its number comes from. */
  from?: string
  /** The kind of question that it answers. */
  kind?: string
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
  /** The version that people can install, while the table is of the next one and the address leads to the older table. */
  installed?: string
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

/** The change that the benchmark found: of the whole test, so that it is the number of its page. */
function briefOf({ change, choice: { named, metric = '' } }: Row): Brief | undefined {
  const by = named?.change ?? change
  if (by === undefined || isSlight(by)) return undefined
  const number = both((language) => share(language, by))
  return { number, of: wayWords(named ? COST : metric, by) }
}

/** That whole jobs cost more with a tool, as a sentence and in a few words. */
export const moreWords = (change: number): Words => ({
  en: `Whole jobs cost ${share('en', change)} more with it.`,
  'pt-br': `Com ele, as tarefas inteiras custam ${share('pt-br', change)} mais.`,
})
const shortMore = (change: number): Words => ({
  en: `Whole jobs cost ${share('en', change)} more`,
  'pt-br': `As tarefas inteiras custam ${share('pt-br', change)} mais`,
})

const NOTHING_LOST: Words = { en: 'nothing is lost', 'pt-br': 'nada se perde' }

/** What the text loses in one short line: the first of the named things, or how many of the facts. */
function losesOf({ lost, choice: { named } }: Row): Words | undefined {
  if (named) return both((language) => lossBadge(language, named.parts))
  if (lost?.en === 'nothing') return NOTHING_LOST
  return lost && { en: `loses ${lost.en}`, 'pt-br': `perde ${lost['pt-br']}` }
}

const SECOND_WHY: Words = {
  en: 'It saves and loses nothing, but in the same test our own way costs less. So it is called only for a text that ours was not tested with.',
  'pt-br':
    'Economiza e não perde nada, mas no mesmo teste o nosso jeito custa menos. Por isso ele só é chamado para um texto com que o nosso não foi testado.',
}

/** The sentence of the program, and after it that of the benchmark where the two do not decide by the same thing. */
const whyOf = ({ reason, said, kind, second }: Renewed, row: Row | undefined): Words =>
  both((language) => {
    if (second && row) return SECOND_WHY[language]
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

/** How a call stands after a newer test of our own program: the table of the program is written before it. */
export type Renewed = Call &
  Pick<CallRow, 'next'> & {
    /** Set for a proven way that comes second: another one of ours beat it in the same test. */
    second?: boolean
  }

/** What a way does that another one of ours is asked before. */
export const SECOND: Words = {
  en: 'for a text that ours was not tested with',
  'pt-br': 'para um texto com que o nosso não foi testado',
}

/** Ways for the same text show the test that compared them, so that their numbers can stand side by side. */
export function sideBySide(calls: Renewed[], choices: Choice[]): Renewed[] {
  return calls.map((call) => {
    const { test, side, standing } = call
    const own = standing === 'on' ? choices.find((one) => one.test === test && one.side === side) : undefined
    const beaten = own?.on ? beatenIn(own, choices) : undefined
    const ours = beaten && calls.some((one) => one.ours && one.standing === 'on' && one.test === beaten.test)
    return beaten && ours
      ? Object.assign({}, call, { test: beaten.test, right: beaten.right, second: true })
      : call
  })
}

const whyFor = (reason: string): Why =>
  Object.values(WHYS).find((one) => one.reason === reason) ?? { reason, said: same(reason) }

/** A start of Claude Code by the start of its id; the rest of it is the side of the test. */
const START = 'claude-short.'

/** A start that the program calls untested, with the test that the benchmark holds of it by now. What is on is up to the program. */
function startOf(call: Call, choices: Choice[]): Renewed | undefined {
  if (!call.id.startsWith(START) || call.test) return undefined
  const own = choices.find(({ ours, plain, side }) => ours && plain && START + side === call.id)
  if (!own || own.on) return undefined
  const waits = own.reason === WAITING ? own.waits : undefined
  return Object.assign({}, call, whyFor(own.reason), {
    test: own.test,
    side: own.side,
    right: own.right,
    counted: true,
    no: waits && WAITS[waits].word,
    standing: waits === 'second recording' ? ('waits' as const) : ('off' as const),
  })
}

/**
 * A call that answers one kind of question is decided by the test in which our own program asked it, as soon as the
 * benchmark holds one. Until the program has a new table, this is newer than what it says about itself.
 */
export function renewed(call: Call, choices: Choice[]): Renewed {
  const start = startOf(call, choices)
  if (start) return start
  const { tool, kind, standing } = call
  const own = choices.find(
    (one) =>
      one.ours && kind !== undefined && one.tool === tool && one.parts.some(({ name }) => name === kind),
  )
  const part = own?.parts.find(({ name }) => name === kind)
  if (!own || !part || own.test === call.test) return call
  const on = own.on && part.on
  return Object.assign({}, call, { no: undefined }, whyFor(on || !own.on ? own.reason : 'no-saving'), {
    test: own.test,
    side: own.side,
    right: own.right,
    counted: true,
    standing: on ? ('on' as const) : ('off' as const),
    next: on && (call.next || standing !== 'on'),
  })
}

function rowOf(call: Renewed, row: Row | undefined): CallRow | PastedRow {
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
    next: call.next,
    second: call.second,
    from: `${call.test} ${call.side}`,
    kind,
    reason,
    no: no ?? QUESTIONS[reason]?.no ?? both((language) => capital(said[language])),
    said,
    brief: row && measured ? briefOf(row) : undefined,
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

/** A call that is off because its tool makes a job dearer says so with the number, and not only that nothing is saved. */
function dearerRow(row: CallRow | PastedRow, dearer: Dearer[]): CallRow | PastedRow {
  const { standing, reason, brief, priced, toned, change } = row
  if (standing !== 'off') return row
  if (reason === 'loses-in-whole-jobs') {
    const found = dearer.find(({ tool }) => tool === row.tool)
    if (!found) return row
    const said = moreWords(found.change)
    const why = both((language) => [said[language], found.why?.[language]].filter(Boolean).join(' '))
    const bad: Toned = { tone: 'bad', catch: false }
    return Object.assign({}, row, {
      no: shortMore(found.change),
      why,
      toned: bad,
      test: found.test ?? row.test,
    })
  }
  if (!brief || !priced || toned.tone !== 'bad' || change <= 0) return row
  return Object.assign({}, row, { no: both((language) => `${brief.number[language]} ${brief.of[language]}`) })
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

const countsOf = (all: Pick<CallRow, 'standing' | 'next'>[]): Counts => {
  const of = (standing: Standing): number => all.filter((one) => one.standing === standing).length
  const next = all.filter((one) => one.standing === 'on' && one.next).length || undefined
  return { all: all.length, on: of('on'), asks: of('asks'), waits: of('waits'), off: of('off'), next }
}

/** What our own program does with each of its calls: the state from its own table, the numbers from the benchmark. */
export function selectOf(
  calls: Renewed[],
  chosen: Map<string, Row>,
  dearer: Dearer[] = [],
): Omit<Select, 'questions' | 'most' | 'tableAt' | 'recorded' | 'installed'> {
  const rows = calls
    .map((call) => dearerRow(rowOf(call, chosen.get(`${call.test} ${call.side}`)), dearer))
    .toSorted(further)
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
        ...selectOf(
          sideBySide(
            CALLS.map((call) =>
              renewed(call, (choiceTable()?.choices ?? []).concat(choiceTable()?.plain ?? [])),
            ),
            choiceTable()?.pasted ?? [],
          ),
          choiceRows(),
          table.dearer,
        ),
        questions: table.rule.length,
        most: table.limit?.usual.most,
        tableAt: TABLE_AT || undefined,
        installed: INSTALLED,
        recorded: recorded === undefined ? undefined : recordedOn(recorded),
      },
    }
  }
  return known.found
}
