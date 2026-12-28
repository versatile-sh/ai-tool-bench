import { EXAM, LENGTHS, isFlavor, type FlavorId, type Length } from '../../../src/data/flavor-lengths.ts'
import type { SwitchOn } from '../../../src/data/short-outputs.server.ts'
import type { Digest } from '../summary/data.server.ts'

/** What is known about a whole job with a flavor. */
export type WholeJob = { is: 'cheaper'; change: number } | { is: 'little' } | { is: 'untested' }

/** One flavor as it is today. */
export type FlavorRow = Length & {
  id: FlavorId
  /** Its id in our own program, by which a person switches it. */
  way: string
  /** Right answers from the short form and from the plain text; none where Claude was not asked. */
  right?: { short: number; plain: number; of: number }
  job: WholeJob
  /** The day of the test or of the count that the row rests on. */
  day: string
}

/** The test of whole jobs that stands for JSON, and the day it was recorded. */
export const JSON_TEST = { id: 'work-flavors-confirm', day: '2026-12-25' }

/** Where the counted tables that no test page holds are published. */
export const COUNTS = 'https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/FUNCTIONS.md'

/** The method and the table of the exam, at the commit of the program that it ran. */
export const EXAM_AT =
  'https://github.com/versatile-sh/setsuzoku/blob/e06247de7bc9f75f80bdb5a58983241921f8b1f9/flavors/EXAM.md#search-history-paths-and-lines-of-several-commands-2026-12-28'

/** The ways that no test of a command names. */
const JSON_WAY = 'flavors.json'
const PAGE_WAY = 'page.pasted-page'

const PAGE_DAY = '2026-12-28'

const jsonRow = ({ answers, sides }: Digest): FlavorRow[] => {
  const change = answers.find(({ id }) => id === JSON_TEST.id)?.answer?.change
  const ways = sides.find(({ id }) => id === JSON_TEST.id)?.list ?? []
  const short = ways.find(({ role }) => role === 'tool')?.right
  const plain = ways.find(({ role }) => role === 'nothing')?.right
  if (change === undefined || !short || !plain) return []
  return [
    {
      id: 'json',
      way: JSON_WAY,
      ...LENGTHS.json,
      right: { short: short.passed, plain: plain.passed, of: short.total },
      job: { is: 'cheaper', change },
      day: JSON_TEST.day,
    },
  ]
}

/** The forms that only the exam counted; one leaves this list when a test with Claude names its command. */
const examRows = (asked: Set<FlavorId>): FlavorRow[] =>
  Object.keys(LENGTHS).flatMap((id): FlavorRow[] => {
    if (!isFlavor(id) || asked.has(id)) return []
    const length: Length = LENGTHS[id]
    return length.exam
      ? [{ id, way: length.exam.way, ...length, job: { is: 'untested' }, day: EXAM.day }]
      : []
  })

/** JSON, every command that a test asked Claude about, and the web page. */
export function flavorRows(digest: Digest, switchOn: SwitchOn): FlavorRow[] {
  const commands = switchOn.commands.flatMap(({ command, way, short, plain, of }): FlavorRow[] => {
    const day = switchOn.tests.find((test) => test.commands.includes(command))?.recorded
    if (!isFlavor(command) || !day) return []
    const length: Length = LENGTHS[command]
    const job: WholeJob = { is: length.exam ? 'untested' : 'little' }
    return [{ id: command, way, ...length, right: { short, plain, of }, job, day }]
  })
  return [
    ...jsonRow(digest),
    ...commands,
    { id: 'web page', way: PAGE_WAY, ...LENGTHS['web page'], job: { is: 'untested' }, day: PAGE_DAY },
    ...examRows(new Set(commands.map(({ id }) => id))),
  ]
}
