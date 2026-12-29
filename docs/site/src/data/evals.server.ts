import { portugueseOf } from '../i18n/portuguese.ts'
import { modelName } from './model-name.ts'
import type { LanguageId } from '../languages.ts'
import { suites, type Suite } from '../suites.ts'
import { labelOf } from './labels.ts'
import { notesOf, type Notes } from './notes.ts'
import { sourceOf } from './ledger.server.ts'
import type { Case, Evidence, Item, Role, Source } from './model.ts'
import { jsonLines, lineWith, proofOf, type ProofLink } from './proof.server.ts'
import { statusOf, type Status, type Words } from './status.ts'
import { caseOf, suiteData } from './store.server.ts'
import { testPath } from './paths.ts'
import { didByModel } from './whole-jobs.ts'

/** One side of the example job: what it used, and how many of its checks it passed. */
export type ExampleSide = {
  arm: string
  name: Record<LanguageId, string>
  role: Role
  command?: string
  values: Record<string, number>
  checks: { name: string; passed: number; total: number }[]
  raw?: string
}

/** One real job of an eval, with a page of both texts when the repository holds them. */
export type Example = {
  item: string
  title?: string
  href?: string
  sides: ExampleSide[]
  proof: ProofLink
}

export type Replay = { command: string; note?: Words }

/** A side of an eval and the line of the result file where its own numbers start. */
export type Side = { arm: string; name: Record<LanguageId, string>; role: Role; proof: ProofLink }

/** Everything a reader needs to judge one eval: the question, how it was run and by whom, and where the proof is. */
/** A side whose quality an eval could not check, with the reason it gives. */
export type LeftOut = { arm: string; name: Record<LanguageId, string>; check: string; reason: Words }

export type Eval = {
  leftOut: LeftOut[]
  notes: Notes
  id: string
  suite: string
  tool: string
  name: Words
  purpose: Words
  toolUrl?: string
  section: 'jobs' | 'pieces' | 'instrument'
  title: string
  question?: string
  concept?: string
  judge?: string
  quality?: string
  tasks?: string
  runs?: string
  agent?: string
  model?: string
  isolation?: string
  date?: string
  limits?: string
  independentItems?: string
  sessions?: { count: number; url?: string }
  items: number
  evidence: Evidence
  source: Source
  measuredBy?: string
  status: Status
  needs: Words
  replay: Replay[]
  page: string
  sides: Side[]
  example?: Example
  files: { result: ProofLink; case: ProofLink; report: ProofLink }
}

const NEEDS: Words = {
  en: 'Linux on x86-64, Docker and Go. No AI model is called, so there is no key and no cost.',
  'pt-br': 'Linux x86-64, Docker e Go. Nenhum modelo de IA é chamado, então não há chave nem custo.',
}

const DIFFERS: Words = {
  en: 'Until the result is measured again, this command reports a difference.',
  'pt-br': 'Até o resultado ser medido de novo, este comando aponta uma diferença.',
}

const STORED: Words = {
  en: 'A program of this test is not released yet, so this command counts again from the stored results and measures nothing.',
  'pt-br':
    'Um programa deste teste ainda não foi lançado, então este comando conta de novo a partir dos resultados guardados e não mede nada.',
}

function replayOf(entry: Case, status: Status): Replay[] {
  const changed = status.provisional && entry.declared !== undefined
  return [
    {
      command: `go run ./cmd/aibench verify ${entry.id}`,
      note: changed ? DIFFERS : entry.inputs.some(({ unreleased }) => unreleased) ? STORED : undefined,
    },
  ]
}

/** The line of the entry of a list that is named so, found by its name because a result split by tool keeps only some entries. */
const entryLine =
  (list: string, field: string, value: string) =>
  (text: string): number | undefined => {
    const lines = jsonLines(text)
    for (let index = 0; lines.has(`/${list}/${index}`); index++) {
      const start = lines.get(`/${list}/${index}/${field}`)
      const line = text.split('\n')[(start ?? 0) - 1]
      if (line?.includes(JSON.stringify(value))) return lines.get(`/${list}/${index}`)
    }
    return undefined
  }

function sideOf(suite: Suite, entry: Case, item: Item, arm: string, href?: string): ExampleSide | undefined {
  const values = Object.fromEntries(
    Object.entries(item.metrics).flatMap(([metric, byArm]) => {
      const value = byArm[arm]
      return value === undefined ? [] : [[metric, value]]
    }),
  )
  const checks = Object.entries(item.outcomes).flatMap(([name, byArm]) => {
    const result = byArm[arm]
    return result ? [{ name, ...result }] : []
  })
  if (Object.keys(values).length === 0 && checks.length === 0) return undefined
  return {
    arm,
    name: labelOf(suite, entry, arm),
    role: entry.arms.find((declared) => declared.name === arm)?.role ?? 'candidate',
    command: item.commands[arm],
    values,
    checks,
    raw: href && item.texts[arm]?.every((ref) => ref.file) ? `${href}/raw/${arm}` : undefined,
  }
}

function exampleOf(suite: Suite, entry: Case): Example | undefined {
  const item = entry.items.find((candidate) => candidate.id === entry.harness.example) ?? entry.items[0]
  if (!item) return undefined
  const href =
    Object.keys(item.texts).length > 0 ? `/${suite.id}/${entry.tool}/${entry.id}/${item.slug}` : undefined
  return {
    item: item.id,
    title: item.title,
    href,
    sides: entry.arms.flatMap((arm) => sideOf(suite, entry, item, arm.name, href) ?? []),
    proof: proofOf(suite, `${suite.results}/${entry.id}.json`, entryLine('items', 'id', item.id)),
  }
}

function sidesOf(suite: Suite, entry: Case): Side[] {
  const path = `${suite.results}/${entry.id}.json`
  return entry.standings.map((standing) => ({
    arm: standing.arm,
    name: labelOf(suite, entry, standing.arm),
    role: standing.role,
    proof: proofOf(
      suite,
      path,
      entry.sidesFromItems ? undefined : entryLine('standings', 'arm', standing.arm),
    ),
  }))
}

function leftOutOf(suite: Suite, entry: Case): LeftOut[] {
  return entry.metrics.flatMap((metric) =>
    Object.entries(metric.except ?? {}).map(([arm, reason]) => ({
      arm,
      name: labelOf(suite, entry, arm),
      check: metric.name,
      reason: { en: reason, 'pt-br': portugueseOf(reason) ?? reason },
    })),
  )
}

function sectionOf(suite: Suite, entry: Case): Eval['section'] {
  if (suite.instrument.includes(entry.id)) return 'instrument'
  const judged = entry.standings.some((standing) => Object.keys(standing.quality).length > 0)
  return didByModel(entry) && judged ? 'jobs' : 'pieces'
}

const described = new WeakMap<Case, Eval>()

/** The description of a test, made once for each reading of its result. */
function evalFrom(suite: Suite, entry: Case): Eval {
  const known = described.get(entry)
  if (known) return known
  const made = describe(suite, entry)
  described.set(entry, made)
  return made
}

function describe(suite: Suite, entry: Case): Eval {
  const { harness } = entry
  const status = statusOf(entry)
  const tool = suite.tools[entry.tool]
  return {
    id: entry.id,
    suite: suite.id,
    tool: entry.tool,
    name: suite.evals[entry.id] ?? { en: entry.title, 'pt-br': entry.title },
    purpose: tool?.purpose ?? { en: '', 'pt-br': '' },
    toolUrl: tool?.url,
    section: sectionOf(suite, entry),
    title: entry.title,
    question: entry.question,
    concept: harness.concept,
    judge: harness.judge,
    quality: harness.quality,
    tasks: harness.tasks,
    runs: harness.runs,
    agent: harness.agent,
    model: harness.model && modelName(harness.model),
    isolation: harness.isolation,
    date: harness.date,
    limits: entry.limits,
    independentItems: entry.independentItems,
    sessions: harness.sessions ? { count: harness.sessions, url: harness.sessionsUrl } : undefined,
    items: entry.items.length,
    evidence: entry.evidence,
    source: sourceOf(entry),
    measuredBy: harness.measuredBy,
    status,
    needs: NEEDS,
    replay: replayOf(entry, status),
    page: testPath(suite.id, entry.tool, entry.id),
    sides: sidesOf(suite, entry),
    leftOut: leftOutOf(suite, entry),
    notes: notesOf(entry),
    example: exampleOf(suite, entry),
    files: {
      result: proofOf(suite, `${suite.results}/${entry.id}.json`),
      case: proofOf(suite, `${suite.cases}/${entry.id}/case.toml`, lineWith('[harness]')),
      report: proofOf(suite, `${suite.results}/${entry.id}.md`),
    },
  }
}

/** Every eval shown, whole jobs first, then single pieces, then the check of the benchmark itself. */
export function evalList(): Eval[] {
  const order = ['jobs', 'pieces', 'instrument']
  return suites
    .flatMap((suite) => suiteData(suite).cases.map((entry) => evalFrom(suite, entry)))
    .toSorted((a, b) => order.indexOf(a.section) - order.indexOf(b.section))
}

export function evalOf(id: string | undefined, tool?: string): Eval | undefined {
  for (const suite of suites) {
    const entry = id === undefined ? undefined : caseOf(suite, id, tool)
    if (entry) return evalFrom(suite, entry)
  }
  return undefined
}
