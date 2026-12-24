import type { Ceiling } from '../../../src/data/ceilings.ts'
import { ceilings, choiceTable } from '../../../src/data/choices.server.ts'
import {
  closestOf,
  jobsIn,
  knownOf,
  NAMED_LOSS,
  passed,
  type Choice,
  type Choices,
  type Known,
  type Named,
  type Part,
} from '../../../src/data/choices.ts'
import { evalList, type Eval } from '../../../src/data/evals.server.ts'
import { firstPartOf, type FirstPart } from '../../../src/data/first-part.ts'
import { labelOf } from '../../../src/data/labels.ts'
import type { Case } from '../../../src/data/model.ts'
import { linkTo } from '../../../src/data/proof.server.ts'
import { report } from '../../../src/data/report.server.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { caseOf, dataVersion } from '../../../src/data/store.server.ts'
import { TASKS } from '../../../src/i18n/asked.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { suiteById, suites, type Suite } from '../../../src/suites.ts'
import { SIMPLER } from '../results/kinds.ts'
import { waiting } from '../results/list.server.ts'
import { answerOfSide, briefScoreOf } from '../score/data.server.ts'
import { toneOf, type Toned } from '../../../src/data/tone.ts'
import { isOpen, share } from '../score/words.ts'
import {
  besides,
  COST_WORDS,
  DOUBTS,
  HOW_WORDS,
  HURTS,
  JOB_KINDS,
  jobWords,
  lostParts,
  PART_WORDS,
  PLAIN_WORDS,
  PROVEN,
  QUESTIONS,
  RECORDING_WORDS,
  small,
  UNTIMED,
  type JobKind,
  type Told,
} from './words.ts'

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

type Home = { suite: Suite; entry: Case; meta: Eval }

/** The test of a choice as this site shows it; nothing while the site does not show it. */
function homeOf({ test, side }: Choice): Home | undefined {
  for (const meta of evalList()) {
    const suite = meta.id === test ? suiteById(meta.suite) : undefined
    const entry = suite && caseOf(suite, test, meta.tool)
    if (suite && entry?.arms.some(({ name }) => name === side)) return { suite, entry, meta }
  }
  return undefined
}

/** A label of a side without the name and the version of its tool, which stand before it. */
const settingOf = (label: string, name: string, version: string): string =>
  small(
    [`${name}\u00a0${version}`, name]
      .reduce(
        (rest, own) => (rest.toLowerCase().startsWith(own.toLowerCase()) ? rest.slice(own.length) : rest),
        label,
      )
      .replace(/^,\s*/, ''),
  )

const nameOf = (tool: string): string => suites.map((suite) => suite.tools[tool]?.name).find(Boolean) ?? tool

/** The name of a side as it stands inside a sentence. */
const insideOf = (name: Words): Words => SIMPLER[name.en] ?? both((language) => small(name[language]))

const same = (text: string): Words => ({ en: text, 'pt-br': text })

/** The name that this site has for a side, also while it does not show the test. */
const sideOf = (side: string): Words => suites.map(({ labels }) => labels[side]).find(Boolean) ?? same(side)

/** What the page of the test answers about the side of a choice. */
const answerOf = ({ side }: Choice, { meta }: Home): Answer | undefined =>
  report(meta).main.arm === side ? briefScoreOf(meta.id, meta.tool)?.answer : answerOfSide(meta, side)

/** Whether the numbers of a choice say anything yet; for a first part the page of the test decides that. */
const tells = ({ reason }: Choice, answer: Answer | undefined): boolean =>
  reason === 'first-part' ? answer !== undefined && !isOpen(answer) : reason !== 'too-few'

/** A few words that stand out in a sentence: a proven change or what got worse, or without a tone what one types. */
export type Tinted = { tone?: 'good' | 'bad' | 'even'; text: Words }

/**
 * The colour of a choice, by the one rule. A gain that is not on yet has a catch: the loss that somebody has to accept,
 * the simpler way, or the proof that is missing. A saving that the table doubts is no gain.
 */
function tonedOf({ on, reason, named }: Choice, answer: Answer | undefined): Toned {
  if (named) return { tone: 'good', catch: true }
  const toned = toneOf(answer)
  if (toned.tone !== 'good') return toned
  return DOUBTS.has(reason) ? { tone: 'even', catch: false } : { tone: 'good', catch: toned.catch || !on }
}

/** The colour of the number inside a sentence: a gain has none where the work got worse. */
const tintOf = ({ tone }: Toned, change: number): Tinted['tone'] =>
  tone === 'good' || (tone === 'bad' && change > 0) ? tone : undefined

/** One choice with its names, its numbers and the sentence about it. */
export type Row = {
  choice: Choice
  on: boolean
  /** Only a person who accepts a named loss may turn it on. */
  named: boolean
  /** The name of the tool, or the way that needs none. */
  name: string
  way?: Words
  /** The setting of the tool that ran, by its name in the test. */
  side: Words
  /** The same without the name of the tool; empty when the tool has only one setting. */
  setting: Words
  /** The test as this site shows it; nothing while the site does not show it. */
  test?: { name: Words; href: string; tool: string }
  passed: number
  /** The change of all examples together, in per cent, as the page of the test gives it. */
  total?: number
  /** The change in the sentence: of all examples, or the typical one without a page; none while it is too early to tell. */
  change?: number
  facts?: { kept: number; of: number }
  /** What is gone from the text, in a few words; nothing where nobody counted it. */
  lost?: Words
  /** The colour of what came out; none while it is too early to tell. */
  toned: Toned
  word: Words
  why: Words
  tinted: Tinted[]
  /** The way without a tool that the sentences name. */
  typed: Tinted[]
  missing?: Words
  behind?: Words
  /** How far the recording is, while it is only a first part. */
  first?: FirstPart
  /** A cost that no number of the test holds. */
  notCounted?: Words
  parts: { name: Words; part: Part }[]
}

const PROVEN_WORD: Words = { en: 'Proven', 'pt-br': 'Comprovado' }

/** A way without a tool as it is typed; the few ordinary words in some of them have a translation. */
const wayOf = (plain: string): Words => PLAIN_WORDS[plain] ?? same(plain)

/** The way without a tool that a side of a test is, where the table names it. */
function wayAt({ plain }: Choices, test: string, side: string): Words | undefined {
  const found = plain.find((one) => one.test === test && one.side === side)?.plain
  return found === undefined ? undefined : wayOf(found)
}

const NOTHING: Words = { en: 'nothing', 'pt-br': 'nada' }

/** What the text of a choice leaves out; a way that is on lost nothing in whole jobs either. */
function goneOf({ on, named }: Choice, facts: Told['facts']): Words | undefined {
  if (named) return both((language) => lostParts(language, named.parts))
  if (!facts) return on ? NOTHING : undefined
  if (facts.lost === 0) return NOTHING
  return {
    en: `${int('en', facts.lost)} of ${int('en', facts.of)} ${facts.kept.en}`,
    'pt-br': `${int('pt-br', facts.lost)} de ${int('pt-br', facts.of)} ${facts.kept['pt-br']}`,
  }
}

function rowOf(table: Choices, choice: Choice): Row {
  const home = homeOf(choice)
  const comparison = home?.entry.comparisons.find(
    ({ arm, against }) => arm === choice.side && against === choice.against,
  )
  const { kept, wanted: of } = comparison?.facts ?? {}
  const facts = kept === undefined || of === undefined ? undefined : { kept, of }
  const total = comparison?.metrics[choice.metric ?? '']?.totalChange
  const answer = home && answerOf(choice, home)
  const change = tells(choice, answer) ? (total ?? choice.typical) : undefined
  const way = choice.plain === undefined ? undefined : wayOf(choice.plain)
  const name = way?.en ?? nameOf(choice.tool)
  const label = (side: string): Words => (home ? labelOf(home.suite, home.entry, side) : sideOf(side))
  const behind = choice.behind === undefined ? undefined : label(choice.behind)
  const beats = choice.behind === undefined ? undefined : wayAt(table, choice.test, choice.behind)
  const first = home && firstPartOf(home.entry.harness.provisional ?? home.entry.declared?.provisional)
  const cost = choice.notCounted
  const notCounted = cost === undefined ? undefined : (COST_WORDS[cost] ?? same(cost))
  const parts = choice.parts.map((part) => ({ name: PART_WORDS[part.name] ?? same(part.name), part }))
  const except = choice.on ? parts.filter(({ part }) => !part.on).map((one) => one.name) : []
  const told: Told = {
    change,
    metric: choice.metric,
    first,
    plain: way !== undefined,
    facts: facts && {
      lost: facts.of - facts.kept,
      of: facts.of,
      kept: TASKS[choice.test]?.kept ?? { en: 'facts', 'pt-br': 'fatos' },
    },
    loss: choice.loss,
    named: choice.named && Object.assign({ how: HOW_WORDS[choice.named.test] }, choice.named),
    onTheseJobs: answer?.onTheseJobs,
    check: choice.check,
    examples: choice.examples,
    questions: table.questions,
    behind: beats ?? (behind && insideOf(behind)),
  }
  const question = QUESTIONS[choice.reason]
  const say = (tell: typeof PROVEN): Words =>
    both((language) => tell(language, told, (en, pt) => (language === 'en' ? en : pt)))
  const side = label(choice.side)
  const why = choice.on ? say(PROVEN) : question ? say(question.why) : same(choice.why)
  const toned: Toned = change === undefined ? { tone: 'none', catch: false } : tonedOf(choice, answer)
  const tone = change === undefined ? undefined : tintOf(toned, change)
  const hurts = say(HURTS[choice.reason] ?? (() => ''))
  const typed: Tinted[] = beats ? [{ text: beats }] : []
  const { named } = choice
  const tinted: (Tinted | undefined)[] = named
    ? [
        { tone: 'good', text: both((language) => share(language, named.change)) },
        { tone: 'even', text: both((language) => lostParts(language, named.parts)) },
      ]
    : [
        tone && { tone, text: both((language) => share(language, change ?? 0)) },
        hurts.en ? { tone: toned.tone === 'good' ? 'even' : 'bad', text: hurts } : undefined,
      ]
  return {
    choice,
    on: choice.on,
    named: named !== undefined,
    name,
    way,
    side,
    setting: way ? same('') : both((language) => settingOf(side[language], name, choice.version)),
    test: home && { name: home.meta.name, href: home.meta.page, tool: home.meta.tool },
    passed: passed(table, choice),
    total,
    change,
    facts,
    lost: goneOf(choice, told.facts),
    toned,
    word: choice.on ? PROVEN_WORD : (question?.no ?? same(choice.reason)),
    why: both((language) => [why[language]].concat(besides(language, except, notCounted)).join(' ')),
    tinted: tinted.flatMap((words) => words ?? []).concat(typed),
    typed,
    missing: choice.on || !question ? undefined : say(question.missing),
    behind,
    first,
    notCounted,
    parts,
  }
}

/** What nobody measured yet; a sentence that this site has no words for stays as the benchmark wrote it. */
function openOf({ choices, missing }: Choices): Words[] {
  const without = choices.filter(({ added }) => !added).length
  const said = ['added_ms'].concat(choices.flatMap(({ notCounted }) => notCounted ?? []))
  const rest = missing.filter((sentence) => !said.some((words) => sentence.includes(words)))
  const time = UNTIMED[without === choices.length ? 'all' : 'some']
  return (without > 0 ? [time] : []).concat(rest.map(same))
}

export type JobRow = {
  id: string
  name: Words
  typed?: string
  kind: JobKind
  known: Known
  /** The tool that came furthest, of those that save. */
  closest?: Row
  /** Every tool that was tested on the job, the one that came furthest first. */
  rows: Row[]
}

/** A tool that waits for its first result, by what it does. */
export type WaitingRow = { tool: string; name: string; what: Words; href: string }

/** How much a whole job can save at most: in usual jobs, in each recording that was counted, and how it was counted. */
export type Limit = { usual: Ceiling; rows: (Ceiling & { name: Words })[]; counted: string }

const COUNTED = 'docs/FUNCTIONS.md'
const COUNTED_AT = '#what-a-whole-job-can-save-at-most'

/** What Claude reads is counted by its requests and by its commands; everything says the number of the bar. */
const asInTheBar = (one: Ceiling): Ceiling => ({ ...one, read: one.parts?.read ?? one.read })

/** Nothing before usual jobs were counted: a limit of special jobs alone would promise too much. */
function limit(): Limit | undefined {
  const all = ceilings().map(asInTheBar)
  const usual = all.find((one) => one.usual && one.without.length > 0)
  const [suite] = suites
  if (!usual || !suite) return undefined
  return {
    usual,
    rows: all.map((one) => Object.assign({ name: RECORDING_WORDS[one.test] ?? same(one.jobs) }, one)),
    counted: `${linkTo(suite, COUNTED).url}${COUNTED_AT}`,
  }
}

/** A way that won in whole jobs although its text loses named things. */
export type Offer = {
  name: Words
  href?: string
  /** A way without any tool. */
  plain: boolean
  /** The change of the price of whole jobs, in per cent. */
  change: number
  parts: Named['parts']
}

/** What the page leads with: what helps a person today, then what is not proven and what costs more. */
export type Today = {
  /** `metric` is what the change is of: the price of whole jobs, or only what there is to read. */
  proven: { name: string; href?: string; job: Words; change: number; metric: string }[]
  offers: { id: string; kind: Words; ways: Offer[] }[]
  /** The shorter ways without a loss that need no tool; `untried` while Claude did no whole jobs with one of them. */
  free: { typed: string[]; untried: boolean }
  dearer: { name: string; href: string; change: number }[]
}

export type Best = {
  today: Today
  version: string
  from: string
  /** How many questions were asked at once. */
  questions: number
  /** The questions of the rule in their order. */
  rule: { reason: string; asks: Words }[]
  limit?: Limit
  /** The jobs with a way that saves without any tool. */
  plain: JobRow[]
  jobs: JobRow[]
  /** Tests that mix several jobs; they choose nothing. */
  mixed: Row[]
  /** What was judged for a text that a person pastes. */
  pasted: Row[]
  waiting: WaitingRow[]
  /** What nobody measured yet, for any choice. */
  open: Words[]
}

const KINDS = Object.keys(JOB_KINDS)

/** The jobs of one kind stand together; inside a kind what helps most comes first: the best known, then the largest saving. */
const inOrder = (a: JobRow, b: JobRow): number =>
  KINDS.indexOf(a.kind) - KINDS.indexOf(b.kind) ||
  (b.closest?.passed ?? -1) - (a.closest?.passed ?? -1) ||
  (a.closest?.change ?? 0) - (b.closest?.change ?? 0) ||
  a.name.en.localeCompare(b.name.en)

/** The tools that made whole jobs cost more, as the pages of their tests answer it. */
function dearerOf(): Today['dearer'] {
  const found = evalList().flatMap((meta) => {
    const answer = briefScoreOf(meta.id, meta.tool)?.answer
    const more = answer?.main === 'price' && answer.change > 0 && toneOf(answer).tone === 'bad'
    return more ? [{ name: nameOf(meta.tool), href: meta.page, change: answer.change }] : []
  })
  return found.filter((one, index) => found.findIndex(({ name }) => name === one.name) === index)
}

function todayOf(tools: JobRow[], plain: JobRow[]): Today {
  const all = tools.concat(plain)
  const offers = new Map<string, Today['offers'][number]>()
  for (const { id, rows } of all)
    for (const { choice, way, name, test } of rows) {
      if (!choice.named) continue
      const offer = offers.get(id) ?? { id, kind: JOB_KINDS[jobWords(id).kind], ways: [] }
      offers.set(id, offer)
      const { change, parts } = choice.named
      offer.ways.push({ name: way ?? same(name), href: test?.href, plain: way !== undefined, change, parts })
    }
  const free = plain.filter(({ rows }) => rows.some((row) => row.on || row.choice.reason === 'candidate'))
  return {
    proven: all.flatMap(({ name: job, rows }) =>
      rows.flatMap((row) =>
        row.on
          ? [
              {
                name: row.name,
                href: row.test?.href,
                job,
                change: row.change ?? 0,
                metric: row.choice.metric ?? '',
              },
            ]
          : [],
      ),
    ),
    offers: [...offers.values()],
    free: {
      typed: free.map(({ typed, name }) => typed ?? small(name.en)),
      untried: free.some(({ rows }) => !rows.some(({ on }) => on)),
    },
    dearer: dearerOf(),
  }
}

function read(): Best | undefined {
  const table = choiceTable()
  if (!table) return undefined
  const jobsOf = (from: Choice[], only?: JobKind): JobRow[] =>
    jobsIn(table, from)
      .map(({ id, choices }): JobRow => {
        const rows = choices.map((choice) => rowOf(table, choice))
        const { name, typed, kind } = jobWords(id)
        return { id, name, typed, kind: only ?? kind, known: knownOf(rows), closest: closestOf(rows), rows }
      })
      .toSorted(inOrder)
  const [tools, plain] = [
    jobsOf(table.choices),
    jobsOf(table.plain, 'plain').filter(({ closest }) => closest),
  ]
  return {
    today: todayOf(tools, plain),
    version: table.version,
    from: table.from,
    questions: table.questions,
    rule: table.reasons
      .slice(0, -1)
      .filter((reason) => reason !== NAMED_LOSS)
      .map((reason) => ({ reason, asks: QUESTIONS[reason]?.asks ?? same(reason) })),
    limit: limit(),
    plain,
    jobs: tools,
    mixed: table.choices.filter(({ job }) => !job).map((choice) => rowOf(table, choice)),
    pasted: table.pasted.map((choice) => rowOf(table, choice)),
    waiting: waiting().map(({ tool, what }) => ({
      tool,
      name: nameOf(tool),
      what,
      href: `/${suites.find((suite) => tool in suite.tools)?.id ?? 'ai'}/${tool}`,
    })),
    open: openOf(table),
  }
}

/** Every choice of the table by its test and its side, also the ones that the page of choices leaves out. */
export function choiceRows(): Map<string, Row> {
  const table = choiceTable()
  const all = table ? table.choices.concat(table.plain) : []
  return new Map(all.map((choice) => [`${choice.test} ${choice.side}`, rowOf(table!, choice)]))
}

let known: { version: string; found: Best | undefined } | undefined

/** Which tool to use for which job, and why, worked out once for each version of the data; nothing before it has decided. */
export function best(): Best | undefined {
  const version = dataVersion()
  if (known?.version !== version) known = { version, found: read() }
  return known.found
}
