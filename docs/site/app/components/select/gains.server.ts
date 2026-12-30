import { startPrices } from '../../../src/data/choices.server.ts'
import { TABLE } from '../../../src/data/select-calls.server.ts'
import {
  kindsAsked,
  switchOnOf,
  type KindTest,
  type ShortTest,
} from '../../../src/data/short-outputs.server.ts'
import type { StartPrices } from '../../../src/data/start-prices.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { choiceRows, type Row } from '../best/data.server.ts'
import { displayTool } from '../bench.tsx'
import { jobWords } from '../best/words.ts'
import { COUNTS, EXAM_AT, flavorRows, JSON_TEST, toneOfSaving, type FlavorRow } from '../flavors/rows.ts'
import { kindWords, lengthWords, refusedWords } from '../flavors/words.ts'
import { AGAIN, smallStart, TEST, type SmallStart } from '../start/data.server.ts'
import { digestOf } from '../summary/data.server.ts'
import { losesOf, moreWords, select, type CallRow } from './data.server.ts'
import {
  ANSWERS,
  cutOf,
  CUT_TEXTS,
  cheaperJob,
  COUNTED_AT,
  EXAM_MORE,
  EXAMINED,
  goneOf,
  JOBS,
  LEFT_OUT,
  LESS_BY_LOSS,
  LOST_MEANS,
  losesFacts,
  NOTHING_GONE,
  ofAll,
  RIGHT_ANSWERS,
  SAME_TEXT,
  shorterText,
  stillThere,
  TOLD_APART,
  TWO_TESTS,
  UNASKED,
  UNTESTED,
  workOf,
} from './gain-words.ts'
import { webPageCall } from './web-page.ts'
import { rightWords, toneFor } from './words.ts'
import { calledOf, textOf, verdicts, type Part, type Verdict, type Verdicts } from './verdicts.server.ts'

/** Who starts a way, and the version that has it. */
export type When = { how: 'on' | 'start' | 'asks' | 'switch'; version: string; out: boolean }

/** What one way did: its result, the picture of it, and a few quiet words. */
export type Side = {
  name?: Words
  tool?: string
  tone: Tone
  badge: Words
  part?: Part
  notes: Words[]
  /** How much the price or the text changed, in per cent. */
  change?: number
  /** Why the result is not green. */
  reason?: Words
}

/** A call of a tool, or one that Claude goes without. */
export type Called = Verdict & { when?: When; /** The result may be chance. */ chance?: boolean }

/** One kind of work that a form of our own does, beside the tools that lose something there. */
export type Own = {
  id: string
  name: Words
  typed?: string
  others: Side[]
  own: Side
  when: When
  said: Words[]
  links: { name: Words; href: string }[]
  /** What a person types to switch it on. */
  way?: string
}

/** The smaller starts of Claude Code with their three prices. */
export type LightStart = {
  prices: StartPrices
  right: SmallStart['four']['right']
  when: When
  way: string
  four?: { prices: StartPrices; right: SmallStart['four']['right']; when: When }
  /** The second test of the same start, with new jobs. */
  again?: { prices: StartPrices; right: SmallStart['four']['right']; href: string }
  href: string
  gone: string
}

export type Gains = {
  called: Called[]
  own: Own[]
  alone: Called[]
  further: Called[]
  start?: LightStart
  /** Why some answers of our own forms are not full. */
  refused?: Words
}

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

const WHOLE = 100

const HOW: Record<CallRow['standing'], When['how']> = {
  on: 'on',
  asks: 'asks',
  waits: 'switch',
  off: 'switch',
}

/** Who starts a call, and the first version that does it like that. */
export const whenOf = ({ id, standing, next }: Pick<CallRow, 'id' | 'standing' | 'next'>): When => ({
  how: HOW[standing] !== 'asks' && TABLE.start.includes(id) ? 'start' : HOW[standing],
  version: (next ? TABLE.upcoming : TABLE.released).slice(1),
  out: !next,
})

const PASTED_JSON = 'read a JSON file, pasted'
const PASTED_LOG = 'read a log, pasted'

/** The job of the benchmark that a form of ours does, where no command names it. */
const JOBS_OF: Partial<Record<string, string>> = { json: PASTED_JSON, 'pasted log': PASTED_LOG }

/** What another tool does with the text of a command: shorter, and something is gone. */
const losing = (row: Row): Side => ({
  name: both(() => displayTool(row.choice.tool)),
  tool: row.choice.tool,
  tone: row.toned.tone,
  badge: losesOf(row) ?? both(() => ''),
  part: textOf(row.facts),
  notes: [shorterText(row.change ?? 0)],
})

/** What another way does with a pasted text in whole jobs: its price first, then what it costs otherwise. */
function pastedWay(row: Row): Side {
  const { choice, toned, change = 0, way } = row
  const [first] = choice.named?.parts ?? []
  const loses = losesOf(row)
  const right = choice.right
  return {
    name: way ?? both(() => displayTool(choice.tool)),
    tool: choice.tool || undefined,
    tone: toneFor('off', toned.tone),
    badge: cheaperJob(choice.named?.change ?? change),
    part: first
      ? textOf({ kept: first.of - first.lost, of: first.of })
      : { of: 'price', is: WHOLE + (choice.named?.change ?? change) },
    notes: [...(first && loses ? [loses] : []), ...(right ? [ofAll(JOBS, right.with, right.of)] : [])],
  }
}

/** What rtk did with the outputs of the exam: red only where its text lost something. */
function examined({ shorter: ours, exam }: FlavorRow): Side[] {
  if (!exam) return []
  const { shorter, lost, of } = exam.rtk
  return [
    {
      name: both(() => 'rtk'),
      tool: 'rtk',
      tone: lost > 0 ? 'bad' : 'even',
      badge: lost > 0 ? losesFacts(exam.rtk) : NOTHING_GONE,
      part: lost > 0 ? textOf({ kept: of - lost, of }) : undefined,
      notes: [
        shorter > 0 ? shorterText(-shorter) : SAME_TEXT,
        ...(lost > 0 && shorter > ours ? [LESS_BY_LOSS] : []),
      ],
    },
  ]
}

/** What the other tools of the same recording did in whole jobs. */
const rivals = ({ beside }: FlavorRow): Side[] =>
  (beside?.tools ?? []).map(({ tool, change, right }) => ({
    name: both(() => displayTool(tool)),
    tool,
    tone: 'even',
    badge: cheaperJob(change),
    part: { of: 'price', is: WHOLE + change },
    notes: [ofAll(JOBS, right.passed, right.total)],
  }))

/** The tools that somebody would use for the same work, each with the result of its own test. */
function othersOf({ id }: FlavorRow, rows: CallRow[], chosen: Map<string, Row>): Row[] {
  const job = JOBS_OF[id]
  if (id === 'json')
    return rows
      .filter((row) => row.job === job && row.tool && row.standing === 'off')
      .flatMap(({ from = '' }) => chosen.get(`${JSON_TEST.id} ${from.split(' ').at(-1)}`) ?? [])
  const same = rows.filter((row) => (job ? row.job === job && row.standing === 'asks' : row.typed?.en === id))
  return same.flatMap((row) => {
    const found = chosen.get(row.from ?? '')
    if (!found || (!job && !row.tool)) return []
    const { facts, change = 0 } = found
    return job || (facts && facts.kept < facts.of && change < 0) ? [found] : []
  })
}

function ownSide(row: FlavorRow): Side {
  const { id, shorter, still, right, kind, job } = row
  const kept = stillThere(still)
  if (job.is === 'cheaper')
    return {
      tone: toneOfSaving(row),
      badge: cheaperJob(job.change),
      part: { of: 'price', is: WHOLE + job.change },
      change: job.change,
      reason: job.asks ? CUT_TEXTS : undefined,
      notes: [kept, ...(job.asks ? [CUT_TEXTS] : []), ...(right ? [ofAll(JOBS, right.short, right.of)] : [])],
    }
  return {
    tone: 'even',
    badge: shorterText(-shorter),
    part: textOf({ kept: still.there, of: still.of }),
    change: -shorter,
    reason: UNTESTED,
    notes: [
      kept,
      right ? ofAll(ANSWERS, right.short, right.of) : UNASKED,
      ...(kind ? [both((language) => kindWords(language, kind, id))] : []),
      UNTESTED,
    ],
  }
}

/** Everything behind a click: what the others did, what ours leaves out, how Claude answered, and what nobody tested. */
function saidOf(row: FlavorRow, others: Row[], kinds: KindTest): Words[] {
  const { id, right, kind, job, exam } = row
  const length = both((language) => {
    const { short, counted } = lengthWords(language, row)
    return language === 'en' ? `Ours: ${short} (${counted}).` : `A nossa: ${short} (${counted}).`
  })
  const answers =
    right && job.is === 'cheaper'
      ? both((language) => rightWords(language, { with: right.short, without: right.plain, of: right.of }))
      : right && RIGHT_ANSWERS(right)
  const refused =
    kind && kinds.refusal.kinds.includes(kind)
      ? both((language) => refusedWords(language, kinds.refusal))
      : undefined
  return [
    ...others.map(({ why, choice, way }) =>
      both((language) => `${way?.[language] ?? displayTool(choice.tool)}: ${why[language]}`),
    ),
    length,
    exam && EXAM_MORE[id],
    exam && exam.rtk.lost > 0 ? LOST_MEANS : undefined,
    exam ? EXAMINED : others.length > 0 && id !== 'json' ? TWO_TESTS : undefined,
    row.cut && cutOf(row.cut, row.still),
    LEFT_OUT[id],
    row.gone && goneOf(row.gone),
    answers,
    refused,
    right && right.short > right.plain ? TOLD_APART : undefined,
  ].flatMap((one) => one ?? [])
}

/** One row for each form of our own that has its numbers; a new one appears with its data. */
export function ownGains(
  flavors: FlavorRow[],
  rows: CallRow[],
  chosen: Map<string, Row>,
  tests: ShortTest[] = [],
  kinds: KindTest = kindsAsked(),
): Own[] {
  return flavors.flatMap((flavor): Own[] => {
    const call = rows.find((row) => row.id === flavor.way)
    if (!call) return []
    const { exam } = flavor
    const others = exam ? [] : othersOf(flavor, rows, chosen)
    const [first] = others
    const pasted = JOBS_OF[flavor.id]
    const job = pasted?.split(',')[0] ?? first?.choice.job
    const known = job === undefined ? undefined : jobWords(job).name
    const asked = tests.find(({ commands }) => commands.includes(flavor.id))
    const pages = others
      .flatMap(({ test }) => test ?? [])
      .filter((test, at, all) => all.findIndex(({ href }) => href === test.href) === at)
    const when = whenOf(call)
    return [
      {
        id: flavor.id,
        name: workOf(flavor.id, known),
        typed: pasted || flavor.id === 'several commands' ? undefined : flavor.id,
        others: exam
          ? examined(flavor)
          : flavor.beside
            ? rivals(flavor)
            : others.map(pasted ? pastedWay : losing),
        own: ownSide(flavor),
        when,
        said: saidOf(flavor, others, kinds),
        links: [
          ...(flavor.beside ? [flavor.beside.test] : []),
          ...pages.map(({ name, href }) => ({ name, href })),
          ...(asked ? [{ name: COUNTED_AT.answers, href: asked.href }] : []),
          ...(exam ? [{ name: COUNTED_AT.exam, href: EXAM_AT }] : []),
          { name: COUNTED_AT.lengths, href: `${COUNTS}#our-own-short-forms` },
        ],
        way: when.how === 'switch' || when.how === 'start' ? flavor.way : undefined,
      },
    ]
  })
}

/** The calls of a tool that saved, but the ones that stand beside a form of our own. */
function calledGains(rows: CallRow[], beside: string[]): Called[] {
  return (['on', 'asks'] as const).flatMap((how) =>
    calledOf(rows, how)
      .filter(({ tool, ours }) => tool && !ours && !beside.includes(tool))
      .map((one) => {
        const { id } = rows.find(({ tool, standing }) => tool === one.tool && standing === how) ?? one
        return Object.assign({}, one, { when: whenOf({ id, standing: how, next: one.next }) })
      }),
  )
}

/** Tools without a clear result, or with more to read: each one once, the dearest first. */
function furtherOf(rows: CallRow[], shown: string[]): Called[] {
  const found = rows
    .filter(({ standing, tool, brief, change }) => standing === 'off' && tool && brief && change !== 0)
    .filter(({ tool = '' }) => !shown.includes(tool))
    .toSorted((a, b) => b.change - a.change)
  return found
    .filter(({ tool }, at) => found.findIndex((one) => one.tool === tool) === at)
    .map(({ id, name, tool, brief, toned, priced, change, why, right, test, facts, loses }) => ({
      id,
      name,
      tool,
      tone: !priced && change > 0 ? 'bad' : toneFor('off', toned.tone),
      badge: both((language) => `${brief?.number[language]} ${brief?.of[language]}`),
      part: priced || change > 0 ? { of: 'price', is: WHOLE + change } : textOf(facts),
      said: [why],
      right,
      at: facts && facts.kept < facts.of ? loses : undefined,
      chance: priced && toned.tone !== 'bad' ? true : undefined,
      test,
    }))
}

function lightStart(rows: CallRow[]): LightStart | undefined {
  const [found, prices] = [smallStart(), startPrices()]
  const pricesOf = (test: string, side: string) =>
    prices.find((one) => one.test === test && one.side === side)
  const partOf = (side: string) => {
    const call = rows.find(({ id }) => id === `claude-short.${side}`)
    const price = pricesOf(TEST, side)
    return call && price && { prices: price, when: whenOf(call), way: call.id }
  }
  const [gentle, four] = [partOf('gentle'), partOf('four-tools')]
  if (!found?.gentle || !gentle) return undefined
  const again = pricesOf(AGAIN, 'gentle')
  return {
    ...gentle,
    right: found.gentle.right,
    four: four && { ...four, right: found.four.right },
    again: again && found.again && { prices: again, ...found.again },
    href: found.href,
    gone: found.gone,
  }
}

/** The whole block from its parts, so that a test can hand it invented ones. */
export function gainsOf(rows: CallRow[], { never }: Pick<Verdicts, 'never'>, own: Own[]): Gains {
  const beside = own.flatMap(({ others }) => others.flatMap(({ tool }) => tool ?? []))
  const alone = never
    .filter(({ tool }) => !tool || !beside.includes(tool))
    .map((one) =>
      Object.assign({}, one, {
        at: one.at ?? rows.find(({ name }) => name === one.name)?.loses,
        said: one.said.length === 0 && one.part ? [moreWords(one.part.is - WHOLE)] : one.said,
      }),
    )
  const shown = [...beside, ...alone.flatMap(({ tool }) => tool ?? [])]
  return { called: calledGains(rows, beside), own, alone, further: furtherOf(rows, shown) }
}

/** What each tool did in our tests and what our own program does there; nothing before the benchmark has chosen. */
export function gains(): Gains | undefined {
  const [found, sorted, digest] = [select(), verdicts(), digestOf('ai', 'flavors')]
  if (!found || !sorted || !digest) return undefined
  const switchOn = switchOnOf('flavors')
  if (!switchOn) return undefined
  const { rows } = found
  const kinds = kindsAsked()
  const tests = [...switchOn.tests, kinds.test]
  const own = ownGains(flavorRows(digest, switchOn, kinds), rows, choiceRows(), tests, kinds)
  const refused = both((language) => refusedWords(language, kinds.refusal))
  const all = gainsOf(rows, sorted, own)
  return { ...all, called: all.called.map(webPageCall), start: lightStart(rows), refused }
}
