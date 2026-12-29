import { PROGRAM_ID } from '../../../src/data/program.ts'
import { answers } from '../../../src/data/answers.server.ts'
import { isFilled, type Answer, type Filled } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { dataVersion, suiteData } from '../../../src/data/store.server.ts'
import type { Tested } from '../../../src/data/tested.ts'
import { toneOf, type Toned } from '../../../src/data/tone.ts'
import { suites } from '../../../src/suites.ts'
import { verdictOf } from '../../../src/machine/verdict.server.ts'
import { fiveOfTest } from '../five/data.server.ts'
import type { Five } from '../five/numbers.ts'
import { homeData } from '../home/data.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { testedWords } from '../score/tested-words.ts'
import { smallStart } from '../start/data.server.ts'
import { select, type CallRow, type PastedRow } from '../select/data.server.ts'
import { verdicts } from '../select/verdicts.server.ts'
import { PASTED, type Said } from '../select/words.ts'
import { howOf } from '../summary/data.server.ts'
import { wholes } from '../whole/data.server.ts'

/** The one use in which a tool without a green answer makes a job cheaper although the text loses something. */
export type Once = { change: number }

/** One tool as the first page shows it: its answer and every measure of the test behind it. */
export type Tool = Toned & {
  tool: string
  answer: Answer
  kept: Words
  what: Words
  href: string
  rows: Filled[]
  /** How much was tested, as a sentence. */
  tested?: Words
  /** Its numbers against nothing installed, with the side that they speak for. */
  five?: Five
  once?: Once
}

/** A command that our own tool answers today, would ask about, or holds back until a last proof. */
export type Made = { id: string; typed: Words; standing: Said }

/** A kind of text that a person pastes, with what our tool does with it and what a whole job then costs less. */
export type Pasted = { id: string; name: Words; standing: 'on' | 'asks'; change: number; next?: boolean }

/** A way that is on before one that asks, then the larger saving. */
const furtherPasted = (a: Pasted, b: Pasted): number =>
  Number(a.standing === 'asks') - Number(b.standing === 'asks') || a.change - b.change

/** One line for each kind of pasted text: a way that is on before one that asks, then the largest saving first. */
export function pastedOf(rows: Pick<PastedRow, 'job' | 'standing' | 'change' | 'next'>[]): Pasted[] {
  const found = rows.flatMap(({ job: id = '', standing, change, next }): Pasted[] => {
    const name = PASTED[id]?.one
    const taken = standing === 'on' || standing === 'asks'
    return name && taken && change < 0 ? [{ id, name, standing, change, next }] : []
  })
  const best = new Map<string, Pasted>()
  for (const way of found.toSorted(furtherPasted)) if (!best.has(way.id)) best.set(way.id, way)
  return [...best.values()].toSorted((a, b) => a.change - b.change)
}

/** The tools that wait for a result: a tool whose recording is complete never stands among them. */
export const stillInTest = (waiting: string[], complete: ReadonlySet<string>): string[] =>
  waiting.filter((tool) => !complete.has(tool))

/** The tools with at least one result from a recording that is complete. */
export const completeTools = (): Set<string> =>
  new Set(answers().flatMap(({ eval: { id }, tool }) => (verdictOf(id, tool).first_part ? [] : [tool])))

/** Our own program has a part of the page and one number for the whole of it, so no test of one part of it speaks here. */
export const withoutOurs = <T extends { tool: string }>(tools: T[]): T[] =>
  tools.filter(({ tool }) => tool !== PROGRAM_ID)

/**
 * Only the price of whole jobs stands in the list: a tool whose answer is another measure waits below it, so
 * that two tools are never compared by two measures.
 */
export function onRuler<T extends { tool: string; answer: Pick<Answer, 'main'> }>(tools: T[]) {
  return {
    priced: tools.filter(({ answer }) => answer.main === 'price'),
    unpriced: tools.flatMap(({ tool, answer }) => (answer.main === 'price' ? [] : [tool])),
  }
}

/** The commands of the calls that are not off, each once with the way that came furthest, which stands first. */
export function commandsOf(rows: CallRow[]): Made[] {
  const commands = new Map<string, Made>()
  for (const { id, typed, standing } of rows)
    if (typed && standing !== 'off' && !commands.has(typed.en))
      commands.set(typed.en, { id, typed, standing })
  return [...commands.values()]
}

/** The largest proven saving of a tool that holds for one way of use only and costs a part of the text. */
function onceOf(tool: string): Once | undefined {
  return suites
    .flatMap((suite) => suiteData(suite).cases)
    .flatMap((entry): Once[] => {
      if (entry.tool !== tool) return []
      const answer = briefScoreOf(entry.id, tool)?.answer
      const { lossy } = toneOf(answer)
      return howOf(entry.id) && answer?.main === 'price' && lossy ? [{ change: answer.change }] : []
    })
    .toSorted((a, b) => a.change - b.change)[0]
}

const amountOf = (tested: Tested, items: Words): Words => ({
  en: testedWords('en', tested, items),
  'pt-br': testedWords('pt-br', tested, items),
})

function collect() {
  const home = homeData()
  const found = select()
  const { priced, unpriced } = onRuler(withoutOurs(home.tools))
  return {
    tools: priced.map(({ tool, answer, kept, what, href, test }): Tool => {
      const score = briefScoreOf(test, tool)
      const rows = score?.card.rows.filter(isFilled) ?? []
      const { tone, catch: caught } = toneOf(answer)
      return {
        tool,
        tone,
        catch: caught,
        answer,
        kept,
        what,
        href,
        rows,
        tested: score?.task && amountOf(score.tested, score.task.items),
        five: fiveOfTest(test, tool),
        once: tone === 'even' ? onceOf(tool) : undefined,
      }
    }),
    waiting: [...stillInTest(home.waiting, completeTools()), ...unpriced],
    claude: home.claude,
    examples: home.examples,
    repository: home.repository,
    ours: found && { counts: found.counts, made: commandsOf(found.rows) },
    pasted: pastedOf(found?.pasted ?? []),
    verdicts: verdicts(),
    start: smallStart(),
    whole: wholes(),
  }
}

export type LandingData = ReturnType<typeof collect>

let known: { version: string; data: LandingData } | undefined

/** Everything the first page shows, read from the result files and kept until one of them changes. */
export function landingData(): LandingData {
  const version = dataVersion()
  if (known?.version !== version) known = { version, data: collect() }
  return known.data
}
