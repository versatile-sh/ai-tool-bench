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

/** The published result of the test that asked about searches, commits, paths and joined lines. */
export const KIND_RESULT = 'sessions/new-forms-result'

/** The kinds of that test; several commands share the answers of one kind. */
const KINDS = ['search', 'history', 'paths', 'joined'] as const

export type Kind = (typeof KINDS)[number]

/** The answers of one kind that were right from the plain output and from the short one. */
export type KindAnswers = { kind: Kind; plain: number; short: number; of: number }

/** The project whose sessions Claude refused on both sides, and the kinds that have no answer from it. */
export type Refusal = { project: string; kinds: Kind[]; projects: number; right: number; of: number }

/** That test: the commands of the kinds that passed their limit, each with the answers of its kind. */
export type KindTest = { commands: Map<string, KindAnswers>; refusal: Refusal; test: ShortTest }

const kindOf = (value: unknown): Kind => {
  const found = KINDS.find((kind) => kind === value)
  if (!found) throw new Error(`unknown kind of a short form: ${String(value)}`)
  return found
}

const list = (value: unknown): unknown[] => {
  if (!Array.isArray(value)) throw new Error('a result of a short form lacks a list')
  return value
}

export function kindsAsked(): KindTest {
  const file: unknown = JSON.parse(readFileSync(join(dataRoot(), KIND_RESULT, 'result.json'), 'utf8'))
  if (!isRecord(file) || !isRecord(file['refusal'])) throw new Error(`${KIND_RESULT}: no refusal`)
  const rows = list(file['kinds']).filter(isRecord)
  const commands = new Map(
    rows
      .filter((row) => row['reads_as_well'] === true)
      .flatMap((row) => {
        const answers: KindAnswers = {
          kind: kindOf(row['kind']),
          plain: count(row['right_plain']),
          short: count(row['right_short']),
          of: count(row['of']),
        }
        return list(row['commands']).map((command) => [text(command), answers] as const)
      }),
  )
  const kinds = list(file['refusal']['kinds']).map(kindOf)
  const refused = rows.find((row) => row['kind'] === kinds[0])
  return {
    commands,
    refusal: {
      project: text(file['refusal']['project']),
      kinds,
      projects: count(refused?.['projects']),
      right: count(refused?.['right_short']),
      of: count(refused?.['of']),
    },
    test: {
      commands: [...commands.keys()],
      projects: count(rows[0]?.['projects']),
      model: text(file['model']),
      recorded: text(file['recorded']),
      href: `${suiteById('ai')?.repository}/blob/main/${KIND_RESULT}/README.md`,
    },
  }
}
