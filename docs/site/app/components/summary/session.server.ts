import { readEvidence } from '../../../src/data/store.server.ts'
import { findTool } from '../../../src/data/tool.server.ts'
import { suiteById } from '../../../src/suites.ts'
import type { Pair, SessionsFile } from './session.ts'

/** The pairs of sessions that a case of this tool published, or none. */
export function sessionsOf(suiteId: string, tool: string): Pair[] {
  const suite = suiteById(suiteId)
  if (!suite) return []
  for (const { id } of findTool(suiteId, tool)?.cases ?? []) {
    const text = readEvidence(suite, id, 'sessions.json')
    if (text === undefined) continue
    const file: SessionsFile = JSON.parse(text)
    const pairs = file.tools.find((one) => one.tool === tool)?.pairs
    if (pairs?.length) return pairs
  }
  return []
}
