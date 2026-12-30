import { commandOf, flagOf } from '../../../src/data/commands.ts'
import { evalOf } from '../../../src/data/evals.server.ts'
import type { Case } from '../../../src/data/model.ts'
import { isFilled, type Filled } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { TASKS } from '../../../src/i18n/asked.ts'
import type { Suite } from '../../../src/suites.ts'
import { paint } from '../../figures/paint.server.ts'
import type { Painted } from '../../figures/painted.ts'
import { answerOfSide, briefScoreOf } from '../score/data.server.ts'
import { toneOf, type Tone } from '../../../src/data/tone.ts'

/** The side of a test of one command where an experienced developer adds the options the command already has. */
const FLAGS = 'expert-flags'

/** One command of a tool: what there is to read without and with it, what gets lost, and what a plain option does. */
export type CommandRow = {
  id: string
  command: Painted
  sides: Filled['sides']
  change: number
  tone: Tone
  helps: boolean
  lost: { count: number; of: number }
  kept: Words
  flag?: { command: Painted; change: number; tone: Tone }
  /** Whether the test had a side with an option of the command; without one nothing can be said about options. */
  tried: boolean
}

/** The command of a test of one command, as it is shown in a list. */
function commandLine(entry: Case): Painted | undefined {
  const base = entry.arms.find((arm) => arm.role === 'baseline')?.name
  const command = entry.fn && base ? commandOf(entry.items, base) : undefined
  return command ? paint(command, 'shell') : undefined
}

function flagRow(suite: Suite, entry: Case, base: string): CommandRow['flag'] {
  const meta = evalOf(entry.id, entry.tool)
  const answer = meta?.suite === suite.id ? answerOfSide(meta, FLAGS) : undefined
  const flag = flagOf(entry.items, base, FLAGS)
  if (!answer || answer.lost || !flag || answer.change >= 0) return undefined
  return { command: paint(flag, 'shell'), change: answer.change, tone: toneOf(answer).tone }
}

function rowOf(suite: Suite, entry: Case): CommandRow | undefined {
  const score = briefScoreOf(entry.id, entry.tool)
  const filled = score?.card.rows.filter(isFilled)
  const read = filled?.find((row) => row.id === 'read')
  const facts = filled?.find((row) => row.id === 'factsRead')
  const command = commandLine(entry)
  const base = entry.arms.find((arm) => arm.role === 'baseline')?.name
  const kept = TASKS[entry.id]?.kept
  if (!score?.answer || !read || !command || !base || !kept) return undefined
  const [, own] = facts?.sides ?? []
  const lost = { count: (own?.of ?? 0) - (own?.value ?? 0), of: own?.of ?? 0 }
  const { change, proven } = score.answer
  return {
    id: entry.id,
    command,
    sides: read.sides,
    change,
    tone: toneOf(score.answer).tone,
    helps: proven && change < 0 && lost.count === 0,
    lost,
    kept,
    flag: flagRow(suite, entry, base),
    tried: entry.arms.some((arm) => arm.name === FLAGS),
  }
}

const share = ({ lost }: CommandRow): number => (lost.of === 0 ? 0 : lost.count / lost.of)

/**
 * The commands where the tool helps and nothing is lost first, then the others by how much they lose. A tool with a
 * single such test keeps it as an ordinary test, since one command makes no list.
 */
export function commandRows(suite: Suite, cases: Case[]): CommandRow[] {
  const rows = cases.flatMap((entry) => (entry.fn ? (rowOf(suite, entry) ?? []) : []))
  if (rows.length < 2) return []
  return rows.toSorted(
    (a, b) => Number(b.helps) - Number(a.helps) || share(a) - share(b) || a.change - b.change,
  )
}
