import { LENGTHS, isFlavor, type FlavorId, type Length } from '../../../src/data/flavor-lengths.ts'
import type { SwitchOn } from '../../../src/data/short-outputs.server.ts'
import type { Digest } from '../summary/data.server.ts'

/** What is known about a whole job with a flavor. */
export type WholeJob = { is: 'cheaper'; change: number } | { is: 'little' } | { is: 'untested' }

/** One flavor as it is today. */
export type FlavorRow = Length & {
  id: FlavorId
  /** Right answers from the short form and from the plain text; none where Claude was not asked. */
  right?: { short: number; plain: number; of: number }
  job: WholeJob
  /** The day of the test or of the count that the row rests on. */
  day: string
}

/** The test of whole jobs that stands for JSON, and the day it was recorded. */
export const JSON_TEST = { id: 'work-flavors-confirm', day: '2026-12-25' }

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
      ...LENGTHS.json,
      right: { short: short.passed, plain: plain.passed, of: short.total },
      job: { is: 'cheaper', change },
      day: JSON_TEST.day,
    },
  ]
}

/** JSON, every command that a test asked Claude about, and the web page. */
export function flavorRows(digest: Digest, switchOn: SwitchOn): FlavorRow[] {
  const commands = switchOn.commands.flatMap(({ command, short, plain, of }): FlavorRow[] => {
    const day = switchOn.tests.find((test) => test.commands.includes(command))?.recorded
    if (!isFlavor(command) || !day) return []
    return [{ id: command, ...LENGTHS[command], right: { short, plain, of }, job: { is: 'little' }, day }]
  })
  return [
    ...jsonRow(digest),
    ...commands,
    { id: 'web page', ...LENGTHS['web page'], job: { is: 'untested' }, day: PAGE_DAY },
  ]
}
