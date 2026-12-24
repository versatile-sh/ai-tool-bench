import type { LanguageId } from '../languages.ts'
import { suiteById, suites, type Suite } from '../suites.ts'
import { caveatOf, sentenceOf, type Facts } from './answers.ts'
import { ledger, mostOnlyOf } from './ledger.server.ts'
import { labelOf } from './labels.ts'
import { IDLE } from './notes.ts'
import type { Group, LedgerSide, Line } from './ledger.ts'
import type { Case, Paired, Source, State } from './model.ts'
import { proofOf, type ProofLink } from './proof.server.ts'
import { perRightOf, type PerRightBlock } from './per-right.ts'
import { byFront, independentOf, type Ranked } from './front.ts'
import { releaseOf, releaseWords } from './release.ts'
import { statusOf, type Words } from './status.ts'
import { caseOf } from './store.server.ts'
import { testPath } from './paths.ts'
import { neverUsed, toolUseOf, type ToolUse } from './tool-use.ts'
import { seenOf } from './seen.ts'

/** Another eval of the same tool and what it found, so that one result never stands for all of them. */
export type Other = { id: string; name: Words; state?: State }

/** What a tool answers on the first page: one sentence from its most telling eval, and where to check it. */
export type Answer = {
  tool: string
  purpose: Words
  eval: { id: string; name: Words; page: string; source: Source; provisional: boolean }
  /** The version the shown test used and, when it is not the newest, which one is. */
  release?: Words
  /** The simpler option and the reference, when the option is what decided the state. */
  versus?: Facts['versus']
  /** The smallest change the shown test could have proven, when its deciding number is not proven. */
  seen?: Words
  /** How often the tool was used in the shown test. */
  use?: ToolUse
  /** What one right result takes, shown right after the saving; only on whole jobs that publish it. */
  perRight?: PerRightBlock
  /** Items that count as separate evidence in the shown test. */
  independent: number
  arm: string
  armName: Record<LanguageId, string>
  state?: State
  sentence: Words
  caveat?: Words
  quality?: Facts['quality']
  change?: Facts['change']
  proof: ProofLink
  others: Other[]
}

type Candidate = Ranked

/**
 * The side that speaks for the tool: the declared headline, else the one of its name, else its newest.
 * A side that a measure left out of judging never speaks while another one was judged.
 */
export function speaker(suite: Suite, group: Group): LedgerSide | undefined {
  const entry = caseOf(suite, group.id, group.tool)
  const left = new Set(entry?.metrics.flatMap((metric) => Object.keys(metric.except ?? {})))
  const candidates = group.sides.filter((side) => side.role === 'candidate')
  const judgedSides = candidates.filter((side) => !left.has(side.arm))
  const sides = judgedSides.length > 0 ? judgedSides : candidates
  const headline = suite.headline[group.id]
  return (
    sides.find((side) => headline?.includes(side.arm)) ??
    sides.find((side) => side.arm === group.tool) ??
    sides.at(-1)
  )
}

function changeOf(group: Group, line: Line | undefined): Facts['change'] {
  for (const of of ['cost', 'tokens', 'lines', 'time'] as const) {
    const measure = line?.measures[of]
    if (measure?.change !== undefined)
      return {
        of,
        percent: measure.change,
        unit: group.unit,
        verdict: measure.verdict,
        says: measure.says,
        unchanged: measure.equal,
        mostOnly: measure.mostOnly,
      }
  }
  return undefined
}

/** The sides that stand for the agent with no tool at all. */
const NOTHING = new Set(['raw', 'no-instruction', 'no-tool'])

/**
 * Whether a simpler option may stand beside a tool: never when its own work is proven worse than without anything,
 * and as the better one only when its quality is held.
 */
function standsBeside(
  entry: Case,
  arm: string,
  reference: string,
  check: string | undefined,
  better: boolean,
) {
  const outcomes = entry.comparisons.find((one) => one.arm === arm && one.against === reference)?.outcomes
  const verdict = (outcomes?.find(({ name }) => name === check) ?? outcomes?.[0])?.verdict
  return better ? verdict === 'held' || verdict === 'better' : verdict !== 'worse'
}

/** The simpler option that gave a side its state, when the comparison with the reference alone would not. */
function versusOf(
  suite: Suite,
  entry: Case,
  side: LedgerSide,
  reference: LedgerSide | undefined,
  state: State | undefined,
): (NonNullable<Facts['versus']> & { arm: string; metrics: Record<string, Paired> }) | undefined {
  if (!reference || !state) return undefined
  const own = entry.comparisons.filter((comparison) => comparison.arm === side.arm)
  const plain = own.find((comparison) => comparison.against === reference.arm)?.state
  if (plain === state) return undefined
  const control = own.find((comparison) => comparison.against !== reference.arm && comparison.state === state)
  return (
    control && {
      arm: control.against,
      control: labelOf(suite, entry, control.against),
      reference: reference.label,
      state: plain,
      metrics: control.metrics,
    }
  )
}

/** A side that does nothing is a check of the measuring, so its own numbers are not offered as an option. */
function simpleOf(group: Group, arm: string): Facts['simple'] {
  if (IDLE.test(arm)) return undefined
  const line = group.sides.find((side) => side.arm === arm)?.lines[0]
  const change = changeOf(group, line)
  return change && { change, state: line?.state }
}

/** The facts of one side of a test against its reference, and the second check that it did worse on, if any. */
export function judged({ group, entry, side, reference }: Candidate): { facts: Facts; caveat?: Words } {
  const [line] = side.lines
  const [without] = reference?.lines ?? []
  const check = line?.qualityName
  const second = line?.second
  const plain = entry.standings.find((standing) => standing.arm === reference?.arm)
  const before = second ? plain?.quality[second.name]?.pct : undefined
  const suite = suiteById(group.suite)
  const tool = suite?.tools[group.tool]?.name ?? group.tool
  const decided =
    suite && line && !line.part ? versusOf(suite, entry, side, reference, line.state) : undefined
  const stands =
    decided &&
    reference &&
    standsBeside(entry, decided.arm, reference.arm, check, line?.state === 'costs-more')
  const versus = stands ? decided : undefined
  const change = changeOf(group, line)
  const beside = change && versus?.metrics[line?.measures[change.of]?.metric ?? '']
  return {
    facts: {
      versus: versus && {
        control: versus.control,
        reference: versus.reference,
        state: versus.state,
        unchanged: beside?.equal,
        mostOnly: mostOnlyOf(beside),
      },
      simple: versus && simpleOf(group, versus.arm),
      tool,
      yardstick: reference && !NOTHING.has(reference.arm) ? reference.label : undefined,
      state: decided && !stands ? decided.state : line?.state,
      quality:
        check && line?.quality && without?.quality
          ? {
              check,
              with: line.quality,
              without: without.quality,
              verdict: line.quality.verdict,
              general: line.quality.general,
            }
          : undefined,
      change,
    },
    caveat:
      second?.worse && before !== undefined ? caveatOf(tool, second.name, second.pct, before) : undefined,
  }
}

function answerOf(candidate: Candidate, others: Candidate[]): Answer | undefined {
  const { group, entry, side } = candidate
  const suite = suiteById(group.suite)
  if (!suite) return undefined
  const { facts, caveat } = judged(candidate)
  return {
    tool: group.tool,
    purpose: suite.tools[group.tool]?.purpose ?? { en: '', 'pt-br': '' },
    eval: {
      id: group.id,
      name: suite.evals[group.id] ?? { en: group.name, 'pt-br': group.name },
      page: testPath(suite.id, group.tool, group.id),
      source: group.source,
      provisional: statusOf(entry).provisional,
    },
    release: releaseWords(suite.tools[group.tool]?.name ?? group.tool, releaseOf(candidate.entry)),
    versus: facts.versus,
    perRight: perRightOf(
      candidate.entry.comparisons.find(
        (comparison) => comparison.arm === side.arm && comparison.against === candidate.reference?.arm,
      ),
    ),
    independent: independentOf(candidate.entry, side.arm),
    seen: seenOf(side.lines[0]?.measures[group.deciding]),
    use: toolUseOf(suite.tools[group.tool]?.name ?? group.tool, side, group.section === 'jobs'),
    arm: side.arm,
    armName: side.label,
    state: facts.state,
    sentence: sentenceOf(facts),
    caveat,
    quality: facts.quality,
    change: facts.change,
    proof: proofOf(suite, `${suite.results}/${group.id}.json`),
    others: others.map((other) => ({
      id: other.group.id,
      name: suite.evals[other.group.id] ?? { en: other.group.name, 'pt-br': other.group.name },
      state: neverUsed(other.side) ? undefined : other.side.lines[0]?.state,
    })),
  }
}

/** The answer of the test in front: the first one in which the tool was used. */
function frontOf(tests: Candidate[]): Answer | undefined {
  const first = tests.find((test) => !neverUsed(test.side))
  return (
    first &&
    answerOf(
      first,
      tests.filter((test) => test !== first),
    )
  )
}

/** Every test of a suite that may stand in front for its tool. */
export function candidatesOf(suite: Suite): Candidate[] {
  return ledger(new URLSearchParams(), suite.id).groups.flatMap((group): Candidate[] => {
    const entry = caseOf(suite, group.id, group.tool)
    const side = speaker(suite, group)
    if (!entry || !side || suite.instrument.includes(group.id)) return []
    return [{ group, entry, side, reference: group.sides.find((other) => other.role === 'baseline') }]
  })
}

/** One answer per tool, in the order of the suite entry. */
export function answers(): Answer[] {
  return suites.flatMap((suite) => {
    const candidates = candidatesOf(suite)
    return Object.keys(suite.tools).flatMap(
      (tool) =>
        frontOf(candidates.filter((candidate) => candidate.group.tool === tool).toSorted(byFront)) ?? [],
    )
  })
}
