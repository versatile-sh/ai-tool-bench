import type { Declared } from './model.ts'
import { armOf, harness as harnessOf, kindFrom } from './parse.ts'

type Raw = Record<string, unknown>

const isRaw = (value: unknown): value is Raw =>
  typeof value === 'object' && value !== null && !Array.isArray(value)
const obj = (value: unknown): Raw => (isRaw(value) ? value : {})
const text = (value: unknown): string | undefined =>
  typeof value === 'string' && value !== '' ? value : undefined
const num = (value: unknown): number | undefined => (typeof value === 'number' ? value : undefined)

/** The harness sentences that change what is measured, so a difference makes a stored result old. */
export const MEASURED = ['tasks', 'runs', 'judge', 'quality', 'isolation', 'agent', 'model'] as const

/** A sentence that needs Portuguese. A model id is a name: it reads the same in every language. */
export const translatable = (value: unknown): string[] =>
  typeof value === 'string' && value !== '' && !/^claude-[\w-]+$/.test(value) ? [value] : []

const SHOWN = ['board', 'concept', 'agent', 'model', 'tasks', 'runs', 'isolation', 'judge', 'quality']

const listOf = (value: unknown): Raw[] => (Array.isArray(value) ? value.map(obj) : [])

/** Every sentence of a case file that a page would show. */
const sentencesOf = (file: Raw): string[] => {
  const harness = obj(file['harness'])
  return [
    file['title'],
    file['question'],
    file['limits'],
    ...[...SHOWN, 'measured_by', 'provisional'].map((key) => harness[key]),
    ...listOf(file['arms']).map((arm) => arm['why']),
    ...listOf(file['comparisons']).map((comparison) => comparison['thesis']),
    ...listOf(file['exhibits']).map((exhibit) => exhibit['title']),
    ...listOf(file['metrics']).flatMap((metric) => Object.values(obj(metric['except']))),
  ].flatMap(translatable)
}

/** The pin of every input, as a commit or a digest. */
export const pinsOf = (inputs: unknown): Record<string, string> =>
  Object.fromEntries(
    Object.entries(obj(inputs)).flatMap(([name, entry]) => {
      const pin = text(obj(entry)['commit']) ?? text(obj(entry)['sha256'])
      return pin ? [[name, pin]] : []
    }),
  )

/** What a parsed case file says about its sides, items, pins, harness and author. */
export function declaredOf(file: unknown): Declared {
  const raw = obj(file)
  const harness = obj(raw['harness'])
  const arms = Array.isArray(raw['arms']) ? raw['arms'] : []
  return {
    arms: arms.flatMap((arm) => text(obj(arm)['name']) ?? []),
    measures: listOf(raw['metrics']).flatMap((metric) => {
      const name = text(metric['name'])
      const check = metric['yes_no'] === true || typeof metric['checklist'] === 'string'
      return name ? [{ name, check }] : []
    }),
    items: num(raw['expect_items']),
    limits: text(raw['limits']),
    pins: pinsOf(raw['inputs']),
    harness: Object.fromEntries(
      MEASURED.flatMap((key) => {
        const value = text(harness[key])
        return value ? [[key, value]] : []
      }),
    ),
    block: harnessOf(raw['harness']),
    sides: arms.flatMap((arm) => armOf(arm) ?? []),
    sentences: sentencesOf(raw),
    kind: kindFrom(harness['measured_by_kind']),
    sessions: num(harness['sessions']),
    sessionsUrl: text(harness['sessions_url']),
    provisional: text(harness['provisional']),
  }
}
