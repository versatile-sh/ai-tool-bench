import { behindIn, losesNamed, luckOf } from '../../../src/data/choices.server.ts'
import { evalList, evalOf, type Eval } from '../../../src/data/evals.server.ts'
import { excerptOf } from '../../../src/data/excerpt.ts'
import type { Segment } from '../../../src/data/facts.ts'
import { firstPartOf, type FirstPart } from '../../../src/data/first-part.ts'
import { wrongOf, type Wrong } from '../../../src/data/wrong.ts'
import { askedIn, jobName, labelled, sharedPrefix, type Proof } from '../../../src/data/proofs.ts'
import { findingsAnswer, type FindingsAnswer } from '../vxc/findings-answer.ts'
import { pledgesOf } from '../../../src/data/pledges.ts'
import { isOurs } from '../../../src/data/own.ts'
import { mainMetric } from '../../../src/data/tools.ts'
import { driftOf, IDLE } from '../../../src/data/notes.ts'
import { isOpen } from './words.ts'
import { itemView, type Side } from '../../../src/data/item.server.ts'
import type {
  Case,
  Comparison,
  Item,
  Paired,
  Pledge,
  ProjectLoss,
  Quality,
  QualityVerdict,
  Verdict,
} from '../../../src/data/model.ts'
import { report } from '../../../src/data/report.server.ts'
import { timeOf, type TimeId } from '../../../src/data/time.ts'
import { wordingsOf, type Wording } from '../../../src/data/requests.server.ts'
import { roundsOf, toldOfRounds } from '../../../src/data/rounds.server.ts'
import {
  type Answer,
  answerOf,
  type Checked,
  CHECKS,
  FIELDS,
  isFilled,
  type Measured,
  type MeasureId,
  type Row,
  METRICS,
  scorecard,
  type Answered,
  type Scorecard,
  withDoubt,
} from '../../../src/data/scorecard.ts'
import { mostOnlyOf } from '../../../src/data/ledger.server.ts'
import { testedOf, type Tested } from '../../../src/data/tested.ts'
import { caseOf, dataVersion } from '../../../src/data/store.server.ts'
import { DEARER_BECAUSE, LEFT_OUT, TASKS, WHY, type Task } from '../../../src/i18n/asked.ts'
import { labelOf } from '../../../src/data/labels.ts'
import { suiteById } from '../../../src/suites.ts'
import { languageFor, paint } from '../../figures/paint.server.ts'
import type { Painted } from '../../figures/painted.ts'
import type { Words } from '../../../src/data/status.ts'

const ROWS = 10
const CHARACTERS = 700

export type SampleSide = {
  /** Absent where the text is withheld. */
  code?: Painted
  value?: number
  facts?: number
  command?: Painted
  /** Why the text is not published. */
  withheld?: Words
}

/** A few lines of one example, what went in and what came out, with what the tool lost marked. */
export type Sample = { wanted?: number; without: SampleSide; with: SampleSide }

/** A proof with its command already coloured. */
export type Example = Proof & { code?: Painted }

export type Asked = { job: string; jobs: number; list: Wording[] }

type Command = { id: string; name: string; code?: Painted; href?: string }

export type Promises = {
  broken: number
  rows: (Omit<Pledge, 'broken'> & { broken: Command[] })[]
  example?: Command & { sample: Sample }
}

/** What a test asked, what it answers and every measure of both sides. */
export type Score = {
  card: Scorecard
  answer?: Answer
  /** Said under the verdict: the project that lost the most right answers with the tool. */
  worst?: ProjectLoss
  task?: Task
  items: number
  /** How much the two compared sides did: said beside every answer. */
  tested: Tested
  /** Said in place of the verdict when the agent never used the tool, so nothing is claimed about it. */
  unused?: Words
  /** Set while the recording is only a first part, which the verdict says beside itself. */
  first?: FirstPart
  /** How far a side that does nothing moved both by itself, where that is proven or nothing is decided yet. */
  idle?: { price: number; time: number; waited?: boolean; proven?: boolean }
  /** The time of a whole job that the columns show. */
  time?: TimeId
  asked?: Asked
  proofs: Example[]
  /** The same jobs with each other side of the test, for a reader who asks about another one. */
  beside?: { arm: string; name: Words; proofs: Example[]; rows: Row[] }[]
  wrong?: Wrong
  /** Said in place of the verdict where a test compares what two programs report. */
  findings?: FindingsAnswer
  /** What the project of the tool promises, where a test checks it promise by promise. */
  promises?: Promises
  /** The command that every row ran, where they all ran one and are told apart by what they ran on. */
  each?: Painted
  /** What the check beside each job says: whether it came out right, or the facts it kept. */
  checkOfRows?: 'right' | 'facts'
  proof: string
}

type Report = ReturnType<typeof report>

/** The tools of a suite that we make. */
const ownOf = ({ suite }: Eval): string[] => suiteById(suite)?.own ?? []

type Arms = [without: string, own: string]

const middle = (values: number[]): number | undefined => {
  const sorted = values.toSorted((a, b) => a - b)
  const half = sorted.length >> 1
  if (sorted.length === 0) return undefined
  return sorted.length % 2 ? sorted[half] : ((sorted[half - 1] ?? 0) + (sorted[half] ?? 0)) / 2
}

type Checks = Pick<Measured, 'right' | 'factsRead' | 'factsAnswer' | 'beside'>

const checked = (one?: Quality): Checked | undefined =>
  one && {
    sides: [one.reference, one.candidate],
    verdict: one.verdict,
    general: one.general,
    alone: one.alone,
    interval: one.interval,
    ...(one.silent && { unasked: true }),
  }

const NAMED = new Set([...CHECKS.factsRead, ...CHECKS.factsAnswer, ...CHECKS.beside])

/** The checks that are not of facts or safety, the one a test names first. */
const otherChecks = (outcomes: Quality[], preferred?: string): Quality[] =>
  outcomes
    .filter((one) => !NAMED.has(one.name))
    .toSorted((a, b) => Number(b.name === preferred) - Number(a.name === preferred))

/** Right answers exist only where a model answered; what else was checked keeps its own name. */
function checksOf(outcomes: Quality[], model: boolean, preferred?: string): Checks {
  const named = (names: string[]): Quality | undefined =>
    names.flatMap((name) => outcomes.filter((one) => one.name === name))[0]
  const rest = otherChecks(outcomes, preferred)
  const beside: Checks['beside'] = model
    ? []
    : rest.map(({ name, reference, candidate, verdict, interval }) => ({
        name,
        sides: [reference, candidate],
        verdict,
        interval,
      }))
  return {
    right: checked(model ? rest[0] : undefined),
    factsRead: checked(named(CHECKS.factsRead)),
    factsAnswer: checked(named(CHECKS.factsAnswer)),
    beside,
  }
}

type Recorded = Pick<Measured, 'factsRead' | 'factsAnswer' | 'mistakes' | 'absent'>

const SAID: Partial<Record<Verdict, QualityVerdict>> = {
  improves: 'better',
  worsens: 'worse',
  'no change': 'held',
}

/** The two parts of the facts and the wrong statements, from the measures that a case declares by their field. */
function factsOf(entry: Case, mean: Measured['mean'], metrics?: Record<string, Paired>): Recorded {
  const nameOf = (field: string): string | undefined =>
    entry.metrics.find((metric) => metric.field === field)?.name
  const pairOf = (field: string): [number, number] | undefined => {
    const name = nameOf(field)
    const [without, own] = name ? [mean(name, 0), mean(name, 1)] : []
    return without === undefined || own === undefined ? undefined : [without, own]
  }
  const out: Recorded = { mistakes: pairOf(FIELDS.mistakes), absent: [] }
  for (const id of ['factsRead', 'factsAnswer'] as const) {
    const name = nameOf(FIELDS[id])
    const pair = pairOf(FIELDS[id])
    if (name && pair)
      out[id] = {
        sides: [
          { passed: 0, total: 0, pct: pair[0], totalOnly: true },
          { passed: 0, total: 0, pct: pair[1], totalOnly: true },
        ],
        verdict: SAID[metrics?.[name]?.verdict ?? 'no data'],
      }
    else if (name) out.absent?.push(id)
  }
  return out
}

function measuredOf(entry: Case, { base, main }: Report, model: boolean, made: string[] = []): Measured {
  const arms: Arms = [base.arm, main.arm]
  const part = main.lines[0]?.part
  const comparison = entry.comparisons.find((one) => one.arm === arms[1] && one.against === arms[0])
  const metrics = part === 'checked' ? comparison?.checked?.metrics : comparison?.metrics
  const standings = part
    ? (entry.parts.find((one) => one.checked === (part === 'checked'))?.standings ?? entry.standings)
    : entry.standings
  const mean: Measured['mean'] = (metric, side) => {
    const pair = metrics?.[metric]
    const total = side === 0 ? pair?.referenceTotal : pair?.candidateTotal
    if (total !== undefined && pair?.n) return total / pair.n
    return standings.find((one) => one.arm === arms[side])?.scores[metric]?.mean
  }
  const checks = checksOf(comparison?.outcomes ?? [], model, main.lines[0]?.qualityName)
  const facts = factsOf(entry, mean, metrics)
  const rounds = model ? roundsOf(entry.id) : undefined
  return {
    model,
    ours: isOurs(made, entry, main.arm),
    ...checks,
    ...facts,
    ...(rounds && toldOfRounds(rounds, entry.items, arms)),
    mean,
    compared: (metric) => {
      const pairs = entry.items.flatMap((item) => {
        const [without, own] = arms.map((arm) => item.metrics[metric]?.[arm])
        return without === undefined || own === undefined ? [] : [[without, own] as const]
      })
      const pair = metrics?.[metric]
      return {
        verdict: pair?.verdict,
        mostOnly: mostOnlyOf(pair),
        typical: pair?.typicalChange,
        interval: pair?.interval,
        median: middle(pairs.flatMap(([without, own]) => (without > 0 ? [100 * (own / without - 1)] : []))),
        same: pairs.filter(([without, own]) => without === own).length,
        of: pairs.length,
      }
    },
  }
}

function sampleSide(
  { text, preview, value, facts, command, withheld }: Side,
  file: string,
  lostIn?: string,
): SampleSide | undefined {
  const pieces = text ?? preview
  const said = { value, facts, command: command === undefined ? undefined : paint(command, 'shell') }
  if (!pieces) return withheld && { ...said, withheld: withheld.reason }
  const { from, lines, more } = excerptOf(pieces, { rows: ROWS, characters: CHARACTERS, lostIn })
  const gap: Segment[] = [{ text: '…' }]
  const after = more && !lines.at(-1)?.at(-1)?.text.endsWith('…') ? [gap] : []
  const shown = [...(from > 1 ? [gap] : []), ...lines, ...after]
  return { ...said, code: paint(shown, languageFor(command ?? '', file), lostIn) }
}

/** A few lines of one example without and with the side `arm`. */
export function sampleOf(
  suite: string,
  tool: string,
  test: string,
  slug: string,
  arm: string,
): Sample | undefined {
  const view = itemView(suite, tool, test, slug)
  const own = view?.arms.find((side) => side.arm === arm)
  if (!view || !own) return undefined
  const file = view.title ?? view.id
  const without = sampleSide(view.baseline, file, arm)
  const after = sampleSide(own, file)
  return without && after ? { wanted: view.wanted, without, with: after } : undefined
}

/** What one side no longer shows, kind by kind, as the result counts it. */
const lostByKind = (facts: NonNullable<Item['facts']>, arm: string): Proof['lost'] =>
  Object.entries(facts.kinds ?? { '': facts }).flatMap(([kind, { wanted, arms }]) => {
    const gone = wanted - (arms[arm] ?? wanted)
    return gone > 0 ? [[kind, gone, wanted]] : []
  })

/** The check that a row of a test shows for each job: whether it came out right, or the facts it said. */
function rowCheck({ outcomes }: Item, check: string | undefined, arms: Arms): Proof['right'] {
  const [without, own] = arms.map((arm) => (check === undefined ? undefined : outcomes[check]?.[arm]))
  return without && own ? [without, own] : undefined
}

/** The check of each job, read from the jobs themselves: a test may compare against a control only. */
function checkOfRows(entry: Case, { main }: Report): string | undefined {
  const names = [...new Set(entry.items.flatMap((item) => Object.keys(item.outcomes)))]
  const preferred = main.lines[0]?.qualityName
  const own = names.filter((name) => !NAMED.has(name))
  return (
    own.find((name) => name === preferred) ??
    own[0] ??
    names.find((name) => CHECKS.factsAnswer.includes(name))
  )
}

/** The loss that the check of right answers names for the side with the tool, if it names one. */
export function worstOf(
  comparisons: Pick<Comparison, 'arm' | 'against' | 'outcomes'>[],
  [without, own]: Arms,
  preferred?: string,
): ProjectLoss | undefined {
  const outcomes = comparisons.find((one) => one.arm === own && one.against === without)?.outcomes ?? []
  const deciding =
    otherChecks(outcomes, preferred)[0] ?? outcomes.find((one) => CHECKS.factsAnswer.includes(one.name))
  return deciding?.largestLoss
}

type Examples = Pick<Score, 'proofs' | 'wrong' | 'each'>

const OF_A_JOB: [id: MeasureId, metrics: string[]][] = [
  ['wait', [METRICS.modelTime]],
  ['total', [METRICS.total]],
  ['reasoned', [METRICS.reasoned]],
  ['thinkingCalls', [METRICS.thinkingCalls]],
  ['requests', [METRICS.requests]],
  ['toolCalls', [METRICS.toolCalls]],
  ['read', [METRICS.fresh, METRICS.cached]],
  ['written', [METRICS.written]],
]

/** The measures of one job, each only where every number it adds up was published for both sides. */
function measuresOf(both: (metric: string) => [number, number] | undefined): Proof['measures'] {
  return OF_A_JOB.flatMap(([id, metrics]) => {
    const parts = metrics.flatMap((metric) => {
      const sides = both(metric)
      return sides ? [sides] : []
    })
    if (parts.length < metrics.length) return []
    const sum = (side: 0 | 1): number => parts.reduce((total, part) => total + part[side], 0)
    return [{ id, value: [sum(0), sum(1)] as [number, number] }]
  })
}

/** Every example of a test with both sides: its main measure, what was lost and what a job added. */
function proofsOf(meta: Eval, entry: Case, sides: Report, model: boolean): Examples {
  const { base, main } = sides
  const metric = model ? METRICS.price : mainMetric(entry)?.name
  if (!metric) return { proofs: [] }
  const check = model ? checkOfRows(entry, sides) : undefined
  const { rows, each } = labelled(entry.items.map((item) => (model ? undefined : item.commands[base.arm])))
  const prefix = model ? sharedPrefix(entry.items.map((item) => item.id)) : ''
  const proofs = entry.items.flatMap((item, index) => {
    const both = (name: string): [number, number] | undefined => {
      const [without, own] = [item.metrics[name]?.[base.arm], item.metrics[name]?.[main.arm]]
      return typeof without === 'number' && typeof own === 'number' ? [without, own] : undefined
    }
    const value = both(metric)
    if (!value || value[0] === 0) return []
    const row = rows[index]
    const named = item.title ? { job: item.title } : jobName(item.id, model ? item.group : undefined, prefix)
    const job = row?.job ?? named.job
    const published = Object.keys(item.texts).length > 0
    const { facts } = item
    const own = facts?.arms[main.arm]
    const right = rowCheck(item, check, [base.arm, main.arm])
    const asked = model ? askedIn(wordingsOf(item.id, entry.id).map(({ text }) => text)) : undefined
    const round = model ? roundsOf(entry.id)?.get(item.id) : undefined
    const proof: Example = {
      id: item.id,
      job,
      ...(!row && named.asks && { asks: named.asks }),
      ...(row?.command && { code: paint(job, 'shell') }),
      value,
      change: 100 * (value[1] / value[0] - 1),
    }
    return [
      Object.assign(
        proof,
        published && {
          href: `/${meta.suite}/${meta.tool}/${meta.id}/${item.slug}`,
          pair: `/${meta.suite}/${meta.tool}/${meta.id}/${item.slug}/pair/${main.arm}`,
        },
        facts &&
          own !== undefined && {
            wanted: facts.wanted,
            kept: [facts.arms[base.arm] ?? facts.wanted, own],
            lost: lostByKind(facts, main.arm),
          },
        right && { right },
        model && { measures: measuresOf(both) },
        asked && { asked },
        round && round.lost > 0 && { untimed: { lost: round.lost, of: round.of } },
      ),
    ]
  })
  const read = entry.metrics.find((spec) => spec.field === FIELDS.factsRead)?.name
  const wrong = model ? wrongOf(proofs, entry.items, read, [base.arm, main.arm], WHY[entry.id]) : undefined
  return { proofs, ...(wrong && { wrong }), ...(each !== undefined && { each: paint(each, 'shell') }) }
}

function promisesOf(meta: Eval, entry: Case): Promises | undefined {
  const found = pledgesOf(entry)
  if (!found) return undefined
  const base = entry.arms.find((arm) => arm.role === 'baseline')?.name ?? ''
  const { rows: labels } = labelled(entry.items.map((item) => item.commands[base]))
  const commandOf = (item: Item): Command => {
    const label = labels[entry.items.indexOf(item)]
    return {
      id: item.id,
      name: label?.job ?? item.id,
      ...(label?.command && { code: paint(label.job, 'shell') }),
      ...(Object.keys(item.texts).length > 0 && {
        href: `/${meta.suite}/${meta.tool}/${meta.id}/${item.slug}`,
      }),
    }
  }
  const { example, broken } = found
  const arm = found.rows[0]?.arm
  const sample = example && arm && sampleOf(meta.suite, meta.tool, meta.id, example.slug, arm)
  return {
    broken,
    rows: found.rows.map((pledge) =>
      Object.assign({}, pledge, {
        broken: entry.items.filter((item) => pledge.broken.includes(item.id)).map(commandOf),
      }),
    ),
    ...(sample && { example: { ...commandOf(example), sample } }),
  }
}

const besideOf = (meta: Eval, entry: Case, sides: Report): NonNullable<Score['beside']> =>
  sides.other.map((side) => ({
    arm: side.arm,
    name: side.label,
    proofs: proofsOf(meta, entry, { ...sides, main: side }, true).proofs,
    rows: withDoubt(scorecard(measuredOf(entry, { ...sides, main: side }, true, ownOf(meta)))).rows,
  }))

function askedOf(entry: Case): Asked | undefined {
  const jobs = entry.items.map((item) => item.id)
  const first = entry.harness.example
  for (const job of first ? [first, ...jobs] : jobs) {
    const list = wordingsOf(job, entry.id)
    if (list.length > 0) return { job, jobs: jobs.length, list }
  }
  return undefined
}

/** A score without the request and the examples, which only the page of a tool shows. */
export type Brief = Omit<Score, 'asked' | 'proofs' | 'beside' | 'wrong' | 'each' | 'checkOfRows'>

/** Whether the rounds that a note speaks of are still left out and every answer that is counted is right. */
function leftOutOf(test: string, { limits }: Case, { rows }: Scorecard): boolean {
  const out = LEFT_OUT[test]
  const right = rows.filter(isFilled).find(({ id }) => id === 'right')
  if (!out || !limits?.includes(`from the internet: ${out.rounds}.`) || !right) return false
  return right.sides.every(({ value, of }) => value === of)
}

/** The test that asked the question of another one again, on examples that nothing had used. */
const ASKED_AGAIN: Record<string, string> = { 'work-flavors-json': 'work-flavors-confirm' }

/** How many examples answered whether the saving of a test was luck; nothing where they did not prove it. */
function answeredOf({ id, suite, tool }: Eval): { answered: Answered } | undefined {
  const again = ASKED_AGAIN[id]
  const meta = again && evalOf(again, tool)
  const entry = meta && meta.suite === suite ? caseFor(meta) : undefined
  if (!meta || !entry) return undefined
  const { base, main } = report(meta)
  const found = entry.comparisons.find(({ arm, against }) => arm === main.arm && against === base.arm)
  return found?.metrics[METRICS.price]?.verdict === 'improves'
    ? { answered: { examples: entry.items.length } }
    : undefined
}

/** The simpler way that the table of choices holds against a tool, where the test itself did not compare the two. */
function unbeatenIn({ id, suite: name, tool }: Eval, entry: Case): Answer['simpler'] {
  const suite = suiteById(name)
  const arm = behindIn(id, tool)
  return suite && arm ? { name: labelOf(suite, entry, arm), more: false } : undefined
}

const hasModel = ({ model }: Eval): boolean => Boolean(model) && model !== 'none'

/** Whether a tool did whole jobs with an AI in any published test. */
const didWholeJobs = (tool: string): boolean => evalList().some((one) => one.tool === tool && hasModel(one))

function briefOf(meta: Eval, entry: Case): Brief {
  const sides = report(meta)
  const model = hasModel(meta)
  const first = firstPartOf(entry.harness.provisional ?? entry.declared?.provisional)
  const card = withDoubt(scorecard(measuredOf(entry, sides, model, ownOf(meta))))
  const { versus } = sides
  const state = sides.main.lines[0]?.state
  const simpler =
    versus && (state === 'saving-not-proven' || state === 'costs-more')
      ? { name: versus.control, more: state === 'costs-more' }
      : unbeatenIn(meta, entry)
  const unused = sides.use?.unused ? sides.use.words : undefined
  if (unused) card.rows = card.rows.map((row) => ('mark' in row ? { ...row, proven: false } : row))
  const findings = findingsAnswer(entry.id)
  const answer = findings ? undefined : answerOf(card, simpler, first)
  if (answer && losesNamed(meta.id, meta.tool)) answer.lost = true
  const luck = answer && luckOf(meta.id, meta.tool)
  if (answer && luck) answer.luck = Object.assign({}, luck, answeredOf(meta))
  const dearer = answer?.proven && answer.change > 0 ? DEARER_BECAUSE[meta.id] : undefined
  const because = dearer ?? sides.use?.hardly
  if (answer && because) answer.because = because
  if (answer && !model && !didWholeJobs(meta.tool)) answer.textOnly = true
  if (answer && leftOutOf(meta.id, entry, card)) answer.leftOut = LEFT_OUT[meta.id]?.said
  const drift = model && answer ? idleOf(entry, sides) : undefined
  const idle = drift?.proven || (answer && isOpen(answer)) ? drift : undefined
  const worst =
    model && answer && !unused
      ? worstOf(entry.comparisons, [sides.base.arm, sides.main.arm], sides.main.lines[0]?.qualityName)
      : undefined
  return {
    card,
    answer,
    ...(worst && { worst }),
    ...(idle && { idle }),
    ...(model && { time: timeOf(entry)?.id }),
    ...(findings && { findings }),
    task: TASKS[meta.id],
    items: sides.count,
    tested: testedOf(entry.items, [sides.base.arm, sides.main.arm], {
      model,
      metric: mainMetric(entry)?.name,
    }),
    ...(unused && { unused }),
    ...(first && { first }),
    proof: `/${meta.suite}/${meta.tool}/proof/${meta.id}`,
  }
}

const caseFor = ({ suite: id, id: test, tool }: Eval): Case | undefined => {
  const suite = suiteById(id)
  return suite && caseOf(suite, test, tool)
}

let known: { version: string; briefs: Map<string, Brief | undefined> } | undefined

/** The score of one test for a list, worked out once for each version of the data. */
export function briefScoreOf(test: string, tool: string): Brief | undefined {
  const version = dataVersion()
  if (known?.version !== version) known = { version, briefs: new Map() }
  const key = `${tool}/${test}`
  if (!known.briefs.has(key)) {
    const meta = evalOf(test, tool)
    const entry = meta && caseFor(meta)
    known.briefs.set(key, meta && entry ? briefOf(meta, entry) : undefined)
  }
  return known.briefs.get(key)
}

/** The change of price and time that a side which does nothing showed against the same reference. */
function idleOf(entry: Case, sides: Report): Brief['idle'] {
  const main = sides.other.find((side) => IDLE.test(side.arm))
  if (!main) return undefined
  const { rows } = scorecard(measuredOf(entry, Object.assign({}, sides, { main }), true))
  const change = (id: 'price' | TimeId): number | undefined => {
    const row = rows.filter(isFilled).find((one) => one.id === id)
    const [without, own] = row?.sides ?? []
    return without?.value && own ? 100 * (own.value / without.value - 1) : undefined
  }
  const clock = timeOf(entry)?.id
  const [price, time] = [change('price'), clock && change(clock)]
  if (price === undefined || time === undefined) return undefined
  return {
    price,
    time,
    ...(clock === 'wait' && { waited: true }),
    ...(driftOf(entry, main.arm)?.proven && { proven: true }),
  }
}

/** What one more side of a test answers, by the rule that speaks for the tool. */
export function answerOfSide(meta: Eval, arm: string): Answer | undefined {
  const entry = caseFor(meta)
  const sides = report(meta)
  const main = sides.other.find((side) => side.arm === arm)
  if (!entry || !main) return undefined
  const model = hasModel(meta)
  const first = firstPartOf(entry.harness.provisional ?? entry.declared?.provisional)
  const card = scorecard(measuredOf(entry, Object.assign({}, sides, { main }), model, ownOf(meta)))
  return answerOf(card, undefined, first)
}

/** The examples of a test without a model as its list of proofs shows them, with the two sides they compare. */
export function textProofsOf(meta: Eval): { proofs: Example[]; without: string; own: string } | undefined {
  const entry = caseFor(meta)
  if (!entry) return undefined
  const sides = report(meta)
  return { proofs: proofsOf(meta, entry, sides, false).proofs, without: sides.base.arm, own: sides.main.arm }
}

export function scoreOf(meta: Eval): Score | undefined {
  const entry = caseFor(meta)
  if (!entry) return undefined
  const brief = briefOf(meta, entry)
  const sides = report(meta)
  return {
    ...brief,
    asked: brief.card.model ? askedOf(entry) : undefined,
    promises: promisesOf(meta, entry),
    ...proofsOf(meta, entry, sides, brief.card.model),
    beside: brief.card.model ? besideOf(meta, entry, sides) : undefined,
    checkOfRows:
      brief.card.model && CHECKS.factsAnswer.includes(checkOfRows(entry, sides) ?? '') ? 'facts' : 'right',
  }
}
