import { join } from 'node:path'
import type { Case } from '../../../src/data/model.ts'
import { isRecord, stampedJson } from '../../../src/data/stamped.server.ts'
import { suiteData } from '../../../src/data/store.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { skillSuite } from '../../../src/suites.ts'
import { SIDES, type Amount, type OfSides, type SideId } from './result.ts'

/** One recorded session, as far as a page needs it. */
export type Session = {
  job: string
  side: SideId
  way: string
  counts: Record<string, Amount>
  /** The checks that it did not pass. A review has none: `found` counts what it missed. */
  failed: string[]
  changes?: string
  notes?: string
}

type Recorded = Omit<Session, 'side'> & { arm: string }

const words = (value: unknown): string | undefined => (typeof value === 'string' && value ? value : undefined)

const listOf = (value: unknown): Record<string, unknown>[] =>
  Array.isArray(value) ? value.filter(isRecord) : []

function sessionOf(raw: Record<string, unknown>): Recorded[] {
  const [job, arm] = [words(raw['task']), words(raw['arm'])]
  const request = isRecord(raw['request']) ? words(raw['request']['id']) : undefined
  if (!job || !arm) return []
  const counts = listOf(raw['counts']).flatMap(({ name, right, of }): [string, Amount][] =>
    typeof name === 'string' && typeof right === 'number' && typeof of === 'number'
      ? [[name, { right, of }]]
      : [],
  )
  return [
    {
      job,
      arm,
      way: request ?? '1',
      counts: Object.fromEntries(counts),
      failed: listOf(raw['checks']).flatMap(({ name, passed }) =>
        passed === false && typeof name === 'string' && !counts.some(([count]) => count === 'found')
          ? [name]
          : [],
      ),
      changes: words(raw['diff']),
      notes: words(raw['check_output']),
    },
  ]
}

const recording = stampedJson((file) => (isRecord(file) ? listOf(file['sessions']).flatMap(sessionOf) : []))

/** The test of a skill, once it is published. */
export const caseOfSkill = (name: string): Case | undefined =>
  suiteData(skillSuite).cases.find(({ tool }) => tool === name)

/** The three sides of a test by the names that the recording gives them. */
export function armsOf({ arms }: Case): OfSides<string> | undefined {
  const named = (role: Case['arms'][number]['role']) => arms.find((arm) => arm.role === role)?.name
  const [alone, sentence, skill] = [named('baseline'), named('control'), named('candidate')]
  return alone && sentence && skill ? { alone, sentence, skill } : undefined
}

/** Every session of a test with the side that a reader knows it by. */
export function sessionsOf(entry: Case): Session[] {
  const arms = armsOf(entry)
  if (!arms) return []
  const known = recording(join(dataRoot(), skillSuite.cases, entry.id, 'recording.json')) ?? []
  return known.flatMap(({ arm, ...session }) => {
    const side = SIDES.find((one) => arms[one] === arm)
    return side ? [{ ...session, side }] : []
  })
}
