import { answers } from '../../../src/data/answers.server.ts'
import { isFilled, type Answer, type Filled } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { dataVersion } from '../../../src/data/store.server.ts'
import { toneOf, type Toned } from '../../../src/data/tone.ts'
import { verdictOf } from '../../../src/machine/verdict.server.ts'
import { homeData } from '../home/data.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { select, type CallRow, type PastedRow, type Select } from '../select/data.server.ts'
import { PASTED, type Counts, type Standing } from '../select/words.ts'

/** One tool as the first page shows it: its answer and every measure of the test behind it. */
export type Tool = Toned & {
  tool: string
  answer: Answer
  kept: Words
  what: Words
  href: string
  rows: Filled[]
}

/** A call that our own tool makes today, would ask about, or holds back until a last proof. */
export type Made = { id: string; typed?: Words; to: Words; standing: Exclude<Standing, 'off'> }

/** A kind of text that a person pastes, with what our tool does with it and what a whole job then costs less. */
export type Pasted = { id: string; name: Words; standing: 'on' | 'asks'; change: number }

/** A way that is on before one that asks, then the larger saving. */
const furtherPasted = (a: Pasted, b: Pasted): number =>
  Number(a.standing === 'asks') - Number(b.standing === 'asks') || a.change - b.change

/** One line for each kind of pasted text: a way that is on before one that asks, then the largest saving first. */
export function pastedOf(rows: Pick<PastedRow, 'job' | 'standing' | 'change'>[]): Pasted[] {
  const found = rows.flatMap(({ job: id = '', standing, change }): Pasted[] => {
    const name = PASTED[id]?.one
    const taken = standing === 'on' || standing === 'asks'
    return name && taken && change < 0 ? [{ id, name, standing, change }] : []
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

/**
 * Only the price of whole jobs stands on the ruler: a tool whose answer is another measure waits below it, so
 * that two tools are never compared by two measures.
 */
export function onRuler<T extends { tool: string; answer: Pick<Answer, 'main'> }>(tools: T[]) {
  return {
    priced: tools.filter(({ answer }) => answer.main === 'price'),
    unpriced: tools.flatMap(({ tool, answer }) => (answer.main === 'price' ? [] : [tool])),
  }
}

/**
 * What our own tool does with each command today, every command once with the way that came furthest. The calls
 * come in that order, so the first of a command is its best.
 */
export function commandsOf(found: Pick<Select, 'on' | 'asks' | 'waits' | 'off'>): {
  counts: Counts
  made: Made[]
} {
  const all = [...found.on, ...found.asks, ...found.waits, ...found.off.flatMap(({ rows }) => rows)]
  const commands = new Map<string, CallRow>()
  for (const row of all) if (row.typed && !commands.has(row.typed.en)) commands.set(row.typed.en, row)
  const rows = [...commands.values()]
  const count = (standing: Standing): number => rows.filter((row) => row.standing === standing).length
  return {
    counts: {
      all: rows.length,
      on: count('on'),
      asks: count('asks'),
      waits: count('waits'),
      off: count('off'),
    },
    made: rows.flatMap(({ id, typed, to, standing }) =>
      standing === 'off' ? [] : [{ id, typed, to, standing }],
    ),
  }
}

function collect() {
  const home = homeData()
  const found = select()
  const { priced, unpriced } = onRuler(home.tools)
  return {
    tools: priced.map(({ tool, answer, kept, what, href, test }): Tool => {
      const rows = briefScoreOf(test, tool)?.card.rows.filter(isFilled) ?? []
      const { tone, catch: caught } = toneOf(answer)
      return { tool, tone, catch: caught, answer, kept, what, href, rows }
    }),
    waiting: [...stillInTest(home.waiting, completeTools()), ...unpriced],
    claude: home.claude,
    examples: home.examples,
    repository: home.repository,
    ours: found && commandsOf(found),
    pasted: pastedOf(found?.pasted ?? []),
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
