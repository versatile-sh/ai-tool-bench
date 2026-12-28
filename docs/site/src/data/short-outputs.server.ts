import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import { suiteById } from '../suites.ts'
import { CALLS } from './select-calls.server.ts'
import { isRecord } from './stamped.server.ts'

/** The published results of the tests that asked Claude about the short form of command output, newest first. */
export const SHORT_RESULTS = ['sessions/short-outputs-again-result', 'sessions/short-outputs-result']

/** The answers about one command that were right from its plain output and from the short one, by the id of its way in our program. */
export type ShortCommand = { command: string; way: string; plain: number; short: number; of: number }

/** One test, with the commands that are shown from it. */
export type ShortTest = {
  commands: string[]
  /** The public projects that each command was asked about. */
  projects: number
  model: string
  /** The day of the recording, such as 2026-12-26. */
  recorded: string
  href: string
}

/** The commands of one tool that a person may switch on, with the tests that asked about them. */
export type SwitchOn = { commands: ShortCommand[]; tests: ShortTest[] }

/** The tool whose short forms the tests asked about. */
const TOOL = 'flavors'

const text = (value: unknown): string => {
  if (typeof value !== 'string') throw new Error('a result of a short form lacks a text')
  return value
}

const count = (value: unknown): number => {
  if (typeof value !== 'number') throw new Error('a result of a short form lacks a number')
  return value
}

/** A command stays here while the program does not switch its way on by itself. */
const isOff = (way: string): boolean => CALLS.some((call) => call.id === way && call.standing !== 'on')

/** What one published result says about each command. */
function read(result: string) {
  const file: unknown = JSON.parse(readFileSync(join(dataRoot(), result, 'result.json'), 'utf8'))
  if (!isRecord(file) || !Array.isArray(file['commands'])) throw new Error(`${result}: no commands`)
  return { result, file, rows: file['commands'].filter(isRecord) }
}

/**
 * What a person may switch on in a tool: only commands that passed the limit of their test and are off.
 * The newest test that asked about a way decides about it, so an older test never stands in for a newer one.
 */
export function switchOnOf(tool: string): SwitchOn | undefined {
  if (tool !== TOOL) return undefined
  const asked = new Set<string>()
  const commands: ShortCommand[] = []
  const tests: ShortTest[] = []
  for (const { result, file, rows } of SHORT_RESULTS.map(read)) {
    const newest = rows.filter((row) => !asked.has(text(row['way'])))
    for (const row of newest) asked.add(text(row['way']))
    const shown = newest.filter((row) => row['reads_as_well'] === true && isOff(text(row['way'])))
    const [first] = shown
    if (!first) continue
    commands.push(
      ...shown.map((row) => ({
        command: text(row['command']),
        way: text(row['way']),
        plain: count(row['right_plain']),
        short: count(row['right_short']),
        of: count(row['of']),
      })),
    )
    tests.push({
      commands: shown.map((row) => text(row['command'])),
      projects: count(first['projects']),
      model: text(file['model']),
      recorded: text(file['recorded']),
      href: `${suiteById('ai')?.repository}/blob/main/${result}/README.md`,
    })
  }
  return commands.length > 0 ? { commands, tests } : undefined
}
