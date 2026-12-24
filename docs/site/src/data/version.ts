import { suites } from '../suites.ts'
import type { Arm, Case } from './model.ts'

/** What the side with the tool states: the side named after the tool, else the one version that all sides with a tool share. */
function ofSides(tool: string, arms: Arm[] = []): string | undefined {
  const sides = arms.filter((arm) => arm.role === 'candidate' && arm.version)
  const named = sides.find((arm) => arm.name === tool)
  if (named) return named.version
  return new Set(sides.map((arm) => arm.version)).size === 1 ? sides[0]?.version : undefined
}

/** The version that was recorded: stated on the side of the result or of the case file, else in the address of the pinned release. */
export function recordedVersion(entry: Case): string | undefined {
  const pin = suites.map((suite) => suite.tools[entry.tool]?.pin).find(Boolean) ?? entry.tool
  return (
    ofSides(entry.tool, entry.arms) ??
    ofSides(entry.tool, entry.declared?.sides) ??
    entry.inputs.find((input) => input.name === pin)?.url?.match(/(?<!go[\d.]*)\d+\.\d+\.\d+/)?.[0]
  )
}

/** The tested version of the tool: the recorded one, else from the limits of the case. */
export function versionOf(entry: Case): string | undefined {
  const recorded = recordedVersion(entry)
  if (recorded) return recorded
  const named = new RegExp(`\\b${entry.tool} (\\d+(?:\\.\\d+)+)`)
  return entry.limits?.split(/The newest releases? on/)[0]?.match(named)?.[1]
}
