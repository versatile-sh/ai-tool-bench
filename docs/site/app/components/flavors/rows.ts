import { asOftenRight } from '../../../src/data/own.ts'
import { EXAM, LENGTHS, isFlavor, type FlavorId, type Length } from '../../../src/data/flavor-lengths.ts'
import type { Kind, KindTest, SwitchOn } from '../../../src/data/short-outputs.server.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Digest } from '../summary/data.server.ts'

/** What is known about a whole job with a flavor. */
export type WholeJob =
  | { is: 'cheaper'; change: number; /** Something is given up, so a person says yes first. */ asks?: true }
  | { is: 'little' }
  | { is: 'untested' }

/** What another tool did with the same jobs: its price against the plain text, and its right answers. */
export type Rival = { tool: string; change: number; right: { passed: number; total: number } }

/** One flavor as it is today. */
export type FlavorRow = Length & {
  id: FlavorId
  /** Its id in our own program, by which a person switches it. */
  way: string
  /** Right answers from the short form and from the plain text; none where Claude was not asked. */
  right?: { short: number; plain: number; of: number }
  /** Set where the right answers are those of a kind that several commands share. */
  kind?: Kind
  job: WholeJob
  /** The other tools of the same recording, where the list of the best ones has no row for them. */
  beside?: { tools: Rival[]; test: { name: Words; href: string } }
  /** The day of the test or of the count that the row rests on. */
  day: string
}

/** The test of whole jobs that stands for JSON, and the day it was recorded. */
export const JSON_TEST = { id: 'work-flavors-confirm', day: '2026-12-25' }

/** The test of whole jobs of the form for pasted logs, and the day it was recorded. */
export const LOG_TEST = { id: 'work-pasted-log', day: '2026-12-29' }

/** The colour of a proven saving of a form of ours: green only while as many jobs are right as with the plain text and nothing is given up. */
export const toneOfSaving = ({ right, job }: Pick<FlavorRow, 'right' | 'job'>): 'good' | 'even' =>
  !('asks' in job) &&
  (!right || asOftenRight({ passed: right.plain, total: right.of }, { passed: right.short, total: right.of }))
    ? 'good'
    : 'even'

/** Where the counted tables that no test page holds are published. */
export const COUNTS = 'https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/FUNCTIONS.md'

/** The method and the table of the exam, at the commit of the program that it ran. */
export const EXAM_AT =
  'https://github.com/versatile-sh/setsuzoku/blob/e06247de7bc9f75f80bdb5a58983241921f8b1f9/flavors/EXAM.md#search-history-paths-and-lines-of-several-commands-2026-12-28'

/** The ways that no test of a command names. */
const JSON_WAY = 'flavors.json'
const LOG_WAY = 'log.pasted-log'

/** The row of a form that a test of whole jobs has proven cheaper. */
const provenRow = (
  { answers, sides }: Digest,
  id: 'json' | 'pasted log',
  way: string,
  test: typeof JSON_TEST,
): FlavorRow[] => {
  const change = answers.find((one) => one.id === test.id)?.answer?.change
  const ways = sides.find((one) => one.id === test.id)?.list ?? []
  const short = ways.find(({ role }) => role === 'tool')?.right
  const plain = ways.find(({ role }) => role === 'nothing')?.right
  if (change === undefined || !short || !plain) return []
  return [
    {
      id,
      way,
      ...LENGTHS[id],
      right: { short: short.passed, plain: plain.passed, of: short.total },
      job: { is: 'cheaper', change },
      day: test.day,
    },
  ]
}

/** The other tools of one recording. */
function besideIn({ sides }: Digest, id: string): FlavorRow['beside'] {
  const found = sides.find((one) => one.id === id)
  const tools = found?.list.flatMap(({ role, arm, change, right }): Rival[] =>
    role === 'simpler' && right ? [{ tool: arm, change, right }] : [],
  )
  return found && tools && { tools, test: { name: found.name, href: found.href } }
}

/** The forms that only the exam counted, with the answers of their kind once Claude was asked. */
const examRows = (asked: Set<FlavorId>, kinds: KindTest): FlavorRow[] =>
  Object.keys(LENGTHS).flatMap((id): FlavorRow[] => {
    if (!isFlavor(id) || asked.has(id)) return []
    const length: Length = LENGTHS[id]
    if (!length.exam) return []
    const row: FlavorRow = { id, way: length.exam.way, ...length, job: { is: 'untested' }, day: EXAM.day }
    const found = kinds.commands.get(id)
    if (!found) return [row]
    const { kind, short, plain, of } = found
    return [{ ...row, kind, right: { short, plain, of }, day: kinds.test.recorded }]
  })

/** JSON, pasted logs and every command that a test asked Claude about, then the forms that only the exam counted. */
export function flavorRows(digest: Digest, switchOn: SwitchOn, kinds: KindTest): FlavorRow[] {
  const commands = switchOn.commands.flatMap(({ command, way, short, plain, of }): FlavorRow[] => {
    const day = switchOn.tests.find((test) => test.commands.includes(command))?.recorded
    if (!isFlavor(command) || !day) return []
    const length: Length = LENGTHS[command]
    const job: WholeJob = { is: length.exam ? 'untested' : 'little' }
    return [{ id: command, way, ...length, right: { short, plain, of }, job, day }]
  })
  return [
    ...provenRow(digest, 'json', JSON_WAY, JSON_TEST),
    ...provenRow(digest, 'pasted log', LOG_WAY, LOG_TEST).map((row) =>
      Object.assign({}, row, {
        beside: besideIn(digest, LOG_TEST.id),
        job: Object.assign({}, row.job, { asks: true }),
      }),
    ),
    ...commands,
    ...examRows(new Set(commands.map(({ id }) => id)), kinds),
  ]
}
