import type { Ceiling } from '../../../src/data/ceilings.ts'
import { ceilings, choiceTable } from '../../../src/data/choices.server.ts'
import {
  closestOf,
  COST,
  jobsIn,
  knownOf,
  isForEveryTool,
  passed,
  WAITING,
  type Choice,
  type Choices,
  type Known,
  type Part,
} from '../../../src/data/choices.ts'
import { evalList, evalOf, type Eval } from '../../../src/data/evals.server.ts'
import { firstPartOf, type FirstPart } from '../../../src/data/first-part.ts'
import { labelOf } from '../../../src/data/labels.ts'
import type { Case } from '../../../src/data/model.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { PROGRAM_ID } from '../../../src/data/program.ts'
import { linkTo } from '../../../src/data/proof.server.ts'
import { report } from '../../../src/data/report.server.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { caseOf, dataVersion, suiteData } from '../../../src/data/store.server.ts'
import { versionOf } from '../../../src/data/version.ts'
import { TASKS } from '../../../src/i18n/asked.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { suiteById, suites, type Suite } from '../../../src/suites.ts'
import { SIMPLER } from '../results/kinds.ts'
import { entries, waiting } from '../results/list.server.ts'
import { shortName } from '../tool/short-names.ts'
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
  listedJob,
  lostParts,
  PART_WORDS,
  PLAIN_WORDS,
  PROVEN,
  QUESTIONS,
  WAITS,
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

const nameOf = (tool: string): string =>
  suites.map((suite) => suite.tools[tool]?.name ?? suite.labels[tool]?.en).find(Boolean) ?? tool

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
 * The colour of a choice, by the one rule. A gain that is not on yet has a catch: the simpler way, or the proof that is
 * missing. A saving that the table doubts is no gain, and one that loses something is yellow. A proven choice is green also before this site shows its test.
 */
function tonedOf({ on, reason, named }: Choice, answer: Answer | undefined): Toned {
  if (named) return { tone: 'even', catch: false }
  if (!answer && on) return { tone: 'good', catch: false }
  const toned = toneOf(answer)
  if (toned.tone !== 'good') return toned
  return DOUBTS.has(reason) ? { tone: 'even', catch: false } : { tone: 'good', catch: toned.catch || !on }
}

/** The colour of the number inside a sentence: yellow where something is lost, and a gain has none where the work got worse. */
const tintOf = ({ tone, lossy }: Toned, change: number): Tinted['tone'] =>
  lossy ? 'even' : tone === 'good' || (tone === 'bad' && change > 0) ? tone : undefined

/** One choice with its names, its numbers and the sentence about it. */
export type Row = {
  choice: Choice
  on: boolean
  /** Only a person who accepts a named loss may turn it on. */
  named: boolean
  /** The work gets worse with it, or nobody can rule that out. */
  worse: boolean
  /** The name of the tool, or the way that needs none. */
  name: string
  way?: Words
  /** The setting of the tool that ran, by its name in the test. */
  side: Words
  /** The same without the name of the tool; empty when the tool has only one setting. */
  setting: Words
  /** The way of a program that nobody can get yet, so its version is not shown. */
  unreleased: boolean
  /** The test as this site shows it; nothing while the site does not show it. */
  test?: { name: Words; href: string; tool: string }
  passed: number
  /** The change of all examples together, in per cent, as the page of the test gives it. */
  total?: number
  /** The change in the sentence: of all examples, or the typical one where the table has no total; none while it is too early to tell. */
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

/** Whether the first check of its whole jobs is proven to stay as good against nothing installed. */
export function heldIn({ test, side, tool, wholeJobs = test }: Choice): boolean {
  const entry = suites
    .flatMap((suite) => suiteData(suite).cases)
    .find((one) => one.id === wholeJobs && one.arms.some(({ name }) => name === side))
  const meta = evalOf(wholeJobs, tool)
  const found = entry ?? (meta && caseOf(suiteById(meta.suite)!, meta.id, meta.tool))
  const own = entry || !meta ? side : report(meta).main.arm
  const base = found?.arms.find(({ role }) => role === 'baseline')?.name
  const pair = found?.comparisons.find(({ arm, against }) => arm === own && against === base)
  const verdict = pair?.outcomes[0]?.verdict
  return verdict === 'held' || verdict === 'better'
}

const waitingWord = ({ reason, waits }: Choice): Words | undefined =>
  reason === WAITING && waits ? WAITS[waits].word : undefined

function rowOf(table: Choices, choice: Choice): Row {
  const home = homeOf(choice)
  const comparison = home?.entry.comparisons.find(
    ({ arm, against }) => arm === choice.side && against === choice.against,
  )
  const { kept, wanted: of } = comparison?.facts ?? {}
  const facts = kept === undefined || of === undefined ? undefined : { kept, of }
  const total = comparison?.metrics[choice.metric ?? '']?.totalChange
  const answer = home && answerOf(choice, home)
  const change = tells(choice, answer) ? (total ?? choice.total ?? choice.typical) : undefined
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
    right: choice.right,
    held: heldIn(choice),
    check: choice.check,
    waits: choice.waits,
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
        { tone: 'even', text: both((language) => share(language, named.change)) },
        { tone: 'even', text: both((language) => lostParts(language, named.parts)) },
      ]
    : [
        tone && { tone, text: both((language) => share(language, change ?? 0)) },
        hurts.en ? { tone: toned.tone === 'good' || toned.lossy ? 'even' : 'bad', text: hurts } : undefined,
      ]
  return {
    choice,
    on: choice.on,
    named: named !== undefined,
    worse: choice.reason === 'no-quality',
    name,
    way,
    side,
    setting: way ? same('') : both((language) => settingOf(side[language], name, choice.version)),
    unreleased:
      home?.entry.publicWith !== undefined &&
      home.entry.arms.some((arm) => arm.name === choice.side && arm.role === 'candidate'),
    test: home && { name: home.meta.name, href: home.meta.page, tool: home.meta.tool },
    passed: passed(table, choice),
    total,
    change,
    facts,
    lost: goneOf(choice, told.facts),
    toned,
    word: choice.on ? PROVEN_WORD : (waitingWord(choice) ?? question?.no ?? same(choice.reason)),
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
  /** The tools that are proven to make this job cost more, the dearest first. */
  avoid?: Dearer[]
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

/** A tool that made whole jobs cost more: the test that says so, by how much, and why. The test is absent while this site does not show it. */
export type Dearer = {
  tool: string
  name: string
  version?: string
  job: Words
  /** The change of the price of whole jobs, in per cent. */
  change: number
  why?: Words
  right?: Choice['right']
  test?: { name: Words; href: string }
}

export type Best = {
  /** The tools that made whole jobs cost more, each once. */
  dearer: Dearer[]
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
  /** The texts to paste that have a proven way. */
  handed: JobRow[]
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

type Costly = Dearer & { id?: string }

/**
 * The tools that made whole jobs cost more, once for each job, by the test that stands in front of its page if that
 * says so. Our own program is no tool that it could call; its own page starts with its result.
 */
function dearerOf(jobs: JobRow[]): Costly[] {
  const front = new Map(entries().map(({ tool, test }) => [tool, test]))
  const isFront = ({ id, tool }: Eval) => Number(front.get(tool) === id)
  const byFront = evalList().toSorted((a, b) => isFront(b) - isFront(a))
  const jobOf = (test: string, tool: string): string | undefined =>
    (
      jobs.find(({ rows }) => rows.some(({ choice }) => choice.test === test && choice.tool === tool)) ??
      jobs.find(({ rows }) => rows.some(({ choice }) => choice.tool === tool))
    )?.id
  const found = byFront.flatMap((meta): Costly[] => {
    const { tool, name: test, page: href } = meta
    const answer = briefScoreOf(meta.id, tool)?.answer
    if (tool === PROGRAM_ID) return []
    if (answer?.main !== 'price' || answer.change <= 0 || toneOf(answer).tone !== 'bad') return []
    const suite = suiteById(meta.suite)
    const entry = suite && caseOf(suite, meta.id, tool)
    const { change, because: why } = answer
    return [
      {
        id: jobOf(meta.id, tool),
        tool,
        name: nameOf(tool),
        version: entry && !entry.publicWith ? versionOf(entry) : undefined,
        job: shortName({ id: meta.id, name: test }),
        change,
        why,
        test: { name: test, href },
      },
    ]
  })
  return found
    .concat(jobs.flatMap(({ id, rows }) => rows.flatMap((row) => dearerIn(id, row))))
    .filter(
      (one, index, all) => all.findIndex(({ id, tool }) => id === one.id && tool === one.tool) === index,
    )
}

const eachOnce = (all: Costly[]): Dearer[] =>
  all.filter((one, index) => all.findIndex(({ tool }) => tool === one.tool) === index)

/**
 * The result of a proven way in the test in which another proven way beat it; nothing while no test compared them.
 * Two numbers for the same text say something only when they come from one test.
 */
export function beatenIn(own: Choice, all: Choice[]): Choice | undefined {
  const rivals = all.filter((one) => one.on && one.job === own.job && one.test !== own.test)
  return all.find(
    (one) =>
      !one.on &&
      one.job === own.job &&
      one.tool === own.tool &&
      one.side === own.side &&
      rivals.some(({ test }) => test === one.test),
  )
}

/** The pasted texts with a proven way, each with the ways that no test proved another one to beat. */
function handedOf(table: Choices): JobRow[] {
  return jobsIn(table, table.pasted).flatMap(({ id, choices }): JobRow[] => {
    const won = choices.filter((one) => one.on && !beatenIn(one, choices)).map((one) => rowOf(table, one))
    if (won.length === 0) return []
    const { name, kind } = jobWords(id)
    return [{ id, name, kind, known: knownOf(won), closest: closestOf(won), rows: won }]
  })
}

/** The same from the table of choices, for a side beside the main one; the whole range has to lie above zero, and the page of its test may not call it unclear. */
function dearerIn(job: string, { choice, name, change, test, toned }: Row): Costly[] {
  const { metric, range, tool, version, right } = choice
  const more = change ?? 0
  if (metric !== COST || !range || range[0] <= 0 || toned.tone === 'even' || isSlight(more) || more < 0)
    return []
  return [
    {
      id: job,
      tool,
      name,
      version,
      job: listedJob(job),
      change: more,
      right,
      test: test && { name: test.name, href: test.href },
    },
  ]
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
  const costly = dearerOf(tools)
  const avoided = (id: string): Dearer[] =>
    costly.filter((one) => one.id === id).toSorted((a, b) => b.change - a.change)
  return {
    dearer: eachOnce(costly),
    version: table.version,
    from: table.from,
    questions: table.questions,
    rule: table.reasons
      .slice(0, -1)
      .filter(isForEveryTool)
      .map((reason) => ({ reason, asks: QUESTIONS[reason]?.asks ?? same(reason) })),
    limit: limit(),
    plain,
    jobs: tools.map((job) => Object.assign({}, job, { avoid: avoided(job.id) })),
    mixed: table.choices.filter(({ job }) => !job).map((choice) => rowOf(table, choice)),
    pasted: table.pasted.map((choice) => rowOf(table, choice)),
    handed: handedOf(table),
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
  const all = table ? table.choices.concat(table.plain, table.pasted) : []
  return new Map(all.map((choice) => [`${choice.test} ${choice.side}`, rowOf(table!, choice)]))
}

let known: { version: string; found: Best | undefined } | undefined

/** Which tool to use for which job, and why, worked out once for each version of the data; nothing before it has decided. */
export function best(): Best | undefined {
  const version = dataVersion()
  if (known?.version !== version) known = { version, found: read() }
  return known.found
}
