import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { createHash } from 'node:crypto'
import { parse as parseToml } from 'smol-toml'
import { dataRoot } from '../root.ts'
import { allSuites, suiteOfCase, suites, type Suite } from '../suites.ts'
import { withStandings } from './bridge.ts'
import { CEILINGS } from './ceilings.ts'
import { START_PRICES } from './start-prices.ts'
import { declaredOf } from './declared.ts'
import type { Case, Declared, SourceKind } from './model.ts'
import { parseCase } from './parse.ts'
import { partsOfTools, standsApart } from './per-tool.ts'
import { missingOf } from './ready.ts'
import { toolOfCase } from './tools.ts'
import { patternsOf, type Pattern } from './facts.ts'
import { watching } from './watching.server.ts'

const SAFE_NAME = /^[\w][\w .-]*$/
/** How long the data stands without a look where the system tells of no change. */
const RECHECK_MS = 30_000
/** Lists that the engine writes beside the results. */
const LISTS = new Set(['index.json', 'best.json'])
const DOCS = 'docs'
const SKILLS = 'skills'

export type SuiteData = {
  cases: Case[]
  facts: Map<string, Map<string, Pattern[]>>
}

/** What each file holds that pages are made from, by its path in the repository. */
type Texts = Map<string, string>

const namesIn = (folder: string): string[] => {
  const path = join(dataRoot(), folder)
  return existsSync(path) ? readdirSync(path).toSorted() : []
}

const filesIn = (folder: string, ending: string): string[] =>
  namesIn(folder).flatMap((name) => (name.endsWith(ending) ? [`${folder}/${name}`] : []))

/** Reads every result, case file and document once. A published output is named by its hash in a result, so it needs no look of its own. */
function readTexts(): Texts {
  const paths = suites
    .flatMap((suite) =>
      filesIn(suite.results, '.json').concat(
        namesIn(suite.cases).map((name) => `${suite.cases}/${name}/case.toml`),
      ),
    )
    .concat(filesIn(DOCS, '.md'), CEILINGS, START_PRICES, filesIn(SKILLS, '.toml'))
  return new Map(
    paths.flatMap((path): [string, string][] => {
      const text = readDocument(path)
      return text === undefined ? [] : [[path, text]]
    }),
  )
}

function fingerprint(texts: Texts): string {
  const hash = createHash('sha1')
  for (const [path, text] of texts) hash.update(`${path}\n${text.length}\n${text}`)
  return hash.digest('hex').slice(0, 16)
}

let root = ''
let version = ''
let stale = true
let told = false
let checked = 0
const loaded = new Map<string, SuiteData>()

/** A fingerprint of what the data files hold, the same on every computer. They are read again only after one of them changed. */
export function dataVersion(now = Date.now()): string {
  const current = dataRoot()
  if (current !== root) {
    root = current
    stale = true
    const folders = suites.flatMap((suite) => [{ path: suite.results }, { path: suite.cases, deep: true }])
    told = watching(root, folders.concat({ path: DOCS }, { path: SKILLS }), {
      changed() {
        stale = true
      },
      lost() {
        told = false
      },
    })
  }
  if (!stale && (told || now - checked < RECHECK_MS)) return version
  stale = false
  checked = now
  const texts = readTexts()
  const next = fingerprint(texts)
  if (next === version) return version
  version = next
  for (const suite of allSuites) loaded.set(suite.id, readSuite(suite, texts))
  return version
}

/** Only what we measured ourselves is read: a case of the engine, or a test of a tool that is ours. */
const measuredByUs = (suite: Suite, tool: string, kind: SourceKind | undefined): boolean =>
  kind === 'bench' || suite.own.includes(tool)

type CaseFiles = { order: Map<string, number>; facts: SuiteData['facts']; declared: Map<string, Declared> }

function readCaseFiles(suite: Suite, texts: Texts): CaseFiles {
  const order = new Map<string, number>()
  const facts: SuiteData['facts'] = new Map()
  const declared = new Map<string, Declared>()
  for (const [path, text] of texts) {
    const [folder, name = '', rest] = path.split('/')
    if (folder !== suite.cases || rest !== 'case.toml' || suiteOfCase(name) !== suite) continue
    try {
      const file = parseToml(text) as {
        tool?: unknown
        order?: unknown
        draft?: unknown
        apart?: unknown
        items?: { id?: unknown; facts?: unknown }[]
      }
      if (file.draft === true || standsApart(file)) continue
      const stated = declaredOf(file)
      const tool = toolOfCase(suite, name, typeof file.tool === 'string' ? file.tool : undefined)
      if (!measuredByUs(suite, tool, stated.kind)) continue
      if (typeof file.order === 'number') order.set(name, file.order)
      declared.set(name, stated)
      facts.set(
        name,
        new Map(
          (file.items ?? []).flatMap((item): [string, Pattern[]][] => {
            const patterns = patternsOf(item.facts)
            return typeof item.id === 'string' && patterns.length > 0 ? [[item.id, patterns]] : []
          }),
        ),
      )
    } catch (error) {
      console.warn(`bench: ${path} could not be read: ${String(error)}`)
    }
  }
  return { order, facts, declared }
}

/** The case file completes a stored result: who measured it, and the whole description while the result has none. */
function withDeclared(entry: Case, stated: Declared | undefined): Case {
  if (!stated) return entry
  const fromCaseFile = !entry.harness.board && stated.block.board !== undefined
  const written = fromCaseFile ? stated.block : entry.harness
  const { kind, sessions, sessionsUrl } = written
  return {
    ...entry,
    declared: stated,
    fromCaseFile,
    harness: {
      ...written,
      kind: kind ?? stated.kind,
      sessions: sessions ?? stated.sessions,
      sessionsUrl: sessionsUrl ?? stated.sessionsUrl,
    },
  }
}

/** Every sentence that the case files of a suite would put on a page. */
export function caseSentences(suite: Suite): string[] {
  return [...readCaseFiles(suite, readTexts()).declared.values()].flatMap((declared) => declared.sentences)
}

/** What every case file of a suite declares, by the id of the case. */
export const caseFiles = (suite: Suite): [string, Declared][] => [
  ...readCaseFiles(suite, readTexts()).declared,
]

/** A declaration without the sides of the other tools that one run held. */
const without = (stated: Declared, tools: Set<string>): Declared =>
  Object.assign({}, stated, {
    arms: stated.arms.filter((name) => !tools.has(name)),
    sides: stated.sides.filter((side) => !tools.has(side.name)),
  })

/** Every result of ours, completed by its case file, whether or not a reader may see it yet. */
export function readCases(
  suite: Suite,
  texts = readTexts(),
  { declared } = readCaseFiles(suite, texts),
): Case[] {
  const results = [...texts].filter(([path]) => {
    const [folder, name = ''] = path.split('/')
    return folder === suite.results && !LISTS.has(name) && suiteOfCase(name) === suite
  })
  const tools = Object.keys(suite.awaited)
  return results
    .flatMap(([path, text]) => {
      const [, name = ''] = path.split('/')
      try {
        const stored: unknown = JSON.parse(text)
        if (standsApart(stored)) return []
        const guests = suite.guests[name.replace(/\.json$/, '')] ?? []
        const parts = partsOfTools(stored, tools, guests)
        return parts.flatMap((part) => {
          const read = parseCase(part, (id, tool) => toolOfCase(suite, id, tool))
          if (!read) return []
          const parsed = guests.includes(read.tool) ? { ...read, publicWith: undefined } : read
          const whole = declared.get(parsed.id)
          const beside = guests.includes(parsed.tool)
            ? (whole?.sides ?? []).flatMap((side) => (side.role === 'candidate' ? [side.name] : []))
            : guests.length > 0
              ? []
              : tools
          const others = new Set(parts.length > 1 ? beside.filter((tool) => tool !== parsed.tool) : [])
          const stated = whole && without(whole, others)
          return [withStandings(withDeclared(parsed, stated), stated?.sides ?? [])]
        })
      } catch (error) {
        console.warn(`bench: ${path} could not be read: ${String(error)}`)
        return []
      }
    })
    .filter((entry) => measuredByUs(suite, entry.tool, entry.harness.kind))
}

function readSuite(suite: Suite, texts: Texts): SuiteData {
  const files = readCaseFiles(suite, texts)
  const { order, facts } = files
  const cases = readCases(suite, texts, files)
    .filter((entry) => {
      const missing = missingOf(suite, entry)
      if (missing.length > 0) console.warn(`bench: ${entry.id} is not shown, it lacks ${missing.join('; ')}`)
      return missing.length === 0
    })
    .toSorted(
      (a, b) => (order.get(a.id) ?? Infinity) - (order.get(b.id) ?? Infinity) || a.id.localeCompare(b.id),
    )
  return { cases, facts }
}

export function suiteData(suite: Suite): SuiteData {
  dataVersion()
  return loaded.get(suite.id) ?? { cases: [], facts: new Map() }
}

/** The test with this id; with the tool too when one recorded run holds several tools. */
export const caseOf = (suite: Suite, id: string, tool?: string): Case | undefined =>
  suiteData(suite).cases.find((entry) => entry.id === id && (tool === undefined || entry.tool === tool))

/** The published text of one side of one item, or undefined when there is none. */
export function readEvidence(suite: Suite, caseId: string, file: string): string | undefined {
  if (!SAFE_NAME.test(caseId) || !SAFE_NAME.test(file)) return undefined
  const path = join(dataRoot(), suite.results, 'evidence', caseId, file)
  return existsSync(path) && statSync(path).isFile() ? readFileSync(path, 'utf8') : undefined
}

/** The names of the documents in the repository. */
export const documentNames = (): string[] => namesIn(DOCS).filter((name) => name.endsWith('.md'))

export function readDocument(path: string): string | undefined {
  const file = join(dataRoot(), path)
  return existsSync(file) ? readFileSync(file, 'utf8') : undefined
}
