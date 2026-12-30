import { createHash } from 'node:crypto'
import { readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { data, redirect } from 'react-router'
import { briefFor } from '../../../src/data/briefs.server.ts'
import { portugueseOf } from '../../../src/i18n/portuguese.ts'
import { answers, candidatesOf, judged, speaker } from '../../../src/data/answers.server.ts'
import { sentenceOf } from '../../../src/data/answers.ts'
import { evalOf, type Eval } from '../../../src/data/evals.server.ts'
import { groupOf } from '../../../src/data/ledger.server.ts'
import {
  METRIC_COLUMNS,
  type LedgerSide,
  type Line,
  type MetricColumn,
  type PassRate,
} from '../../../src/data/ledger.ts'
import type { Case, Item, PerRight, Verdict } from '../../../src/data/model.ts'
import { itemView } from '../../../src/data/item.server.ts'
import { withSideNames, labelOf } from '../../../src/data/labels.ts'
import { seriesOf } from '../../../src/data/numbers.server.ts'
import { compareReleases, releaseOf, type Release } from '../../../src/data/release.ts'
import { report } from '../../../src/data/report.server.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { caseOf, suiteData } from '../../../src/data/store.server.ts'
import { instrumentCases } from '../../../src/data/tools.ts'
import { toolUseOf } from '../../../src/data/tool-use.ts'
import { joinedOf } from '../../../src/data/weighted.server.ts'
import { jobName, sharedPrefix } from '../../../src/data/proofs.ts'
import { didByModel } from '../../../src/data/whole-jobs.ts'
import { workOf, type Folders } from '../../../src/data/work.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { languageOf } from '../../../src/languages.ts'
import { suiteById, type Awaited, type Suite } from '../../../src/suites.ts'
import { fiveOfTest } from '../five/data.server.ts'
import { entries, type Entry } from '../results/list.server.ts'
import { briefScoreOf, scoreOf, worstOf } from '../score/data.server.ts'
import type { Painted } from '../../figures/painted.ts'
import { commandRows, type CommandRow } from './commands.server.ts'

export type Section = 'jobs' | 'pieces'

/** One test in a list: enough to name it and to say what came out. */
export type TestRow = {
  id: string
  name: Words
  section: Section
  version?: string
  /** Nobody can get the tested program yet, so there is no version to show. */
  unreleased?: true
  deciding: MetricColumn
  before?: number
  after?: number
  line?: Line
  /** The words of a test that answers without a number. */
  word?: Words
  /** The answer that the page of the test gives, so the list says the same number. */
  answer?: Answer
  /** Said in place of a verdict when the tool was installed and never used. */
  unused?: Words
  /** The command of a test of one command; such tests stand together as one entry. */
  command?: Painted
}

const words = (text: string): Words => ({ en: text, 'pt-br': portugueseOf(text) ?? text })

const isJobs = (entry: Case): boolean =>
  didByModel(entry) && entry.standings.some((standing) => Object.keys(standing.quality).length > 0)

function sidesOf(suite: Suite, entry: Case): { base?: LedgerSide; main?: LedgerSide; row: TestRow } {
  const section = isJobs(entry) ? 'jobs' : 'pieces'
  const group = groupOf(suite, entry, section, true)
  const base = group.sides.find((side) => side.role === 'baseline')
  const main = speaker(suite, group) ?? group.sides.find((side) => side.role !== 'baseline')
  const line = main?.lines[0]
  const use = main && toolUseOf(suite.tools[entry.tool]?.name ?? entry.tool, main, section === 'jobs')
  const { tested, unreleased }: Release = releaseOf(entry)
  return {
    base,
    main,
    row: {
      id: entry.id,
      name: suite.evals[entry.id] ?? words(entry.title),
      section,
      version: unreleased ? undefined : tested,
      unreleased,
      deciding: group.deciding,
      before: base?.lines[0]?.measures[group.deciding]?.value,
      after: line?.measures[group.deciding]?.value,
      line,
      unused: use?.unused ? use.words : undefined,
    },
  }
}

/** The tests of one tool, the main one first and whole jobs before single steps. The self-check has tests and no answer. */
function testsOf(suite: Suite, tool: string) {
  const answer = answers().find(
    (candidate) => candidate.tool === tool && candidate.eval.page.startsWith(`/${suite.id}/`),
  )
  const order = answer
    ? [answer.eval.id, ...answer.others.map((other) => other.id)]
    : instrumentCases(suite, suiteData(suite).cases)
        .filter((entry) => entry.tool === tool)
        .map((entry) => entry.id)
  const [lead] = order
  if (!lead) return undefined
  const cases = suiteData(suite)
    .cases.filter((entry) => entry.tool === tool && order.includes(entry.id))
    .toSorted((a, b) => order.indexOf(a.id) - order.indexOf(b.id))
  const tests = cases.map((entry) => {
    const sided = Object.assign(sidesOf(suite, entry), { entry })
    const score = briefScoreOf(entry.id, entry.tool)
    sided.row.answer = score?.answer
    sided.row.word = score?.findings?.word
    return sided
  })
  const commands = commandRows(suite, cases)
  for (const { row } of tests) row.command = commands.find((one) => one.id === row.id)?.command
  return { answer, lead, commands, tests: inListOrder(tests, commands) }
}

/** Whole jobs first, then the single steps, then the single commands in the order of their card. */
function inListOrder<Test extends { row: TestRow }>(tests: Test[], commands: CommandRow[]): Test[] {
  const ranked = commands.map((command) => command.id)
  const rankOf = ({ row }: Test): number => {
    if (row.section === 'jobs') return 0
    if (!row.command) return 1
    const at = ranked.indexOf(row.id)
    return 2 + (at < 0 ? ranked.length : at)
  }
  return tests.toSorted((a, b) => rankOf(a) - rankOf(b))
}

const newestFirst = (versions: string[]): string[] =>
  [...new Set(versions)].toSorted((a, b) => compareReleases(b, a))

const howMany = (each: boolean[]): 'all' | 'some' | undefined =>
  each.length > 0 && each.every(Boolean) ? 'all' : each.some(Boolean) ? 'some' : undefined

/** What every page of a tool shows: its name, its tests, the versions they used and the test that has no result yet. */
export function toolHead(suiteId: string, tool: string) {
  const suite = suiteById(suiteId)
  const found = suite && testsOf(suite, tool)
  const awaited: Awaited | undefined = suite?.awaited[tool]
  if (!suite || (!found && !awaited)) return undefined
  const tests = found?.tests ?? []
  return {
    suite: suite.id,
    tool,
    name: suite.tools[tool]?.name ?? tool,
    what: suite.tools[tool]?.what ?? suite.tools[tool]?.purpose,
    url: suite.tools[tool]?.url,
    release: suite.tools[tool]?.release,
    versions: newestFirst(tests.flatMap(({ row }) => row.version ?? [])),
    unreleased: howMany(tests.map(({ row }) => row.unreleased === true)),
    newest: newestFirst(tests.flatMap(({ entry }) => releaseOf(entry).newest ?? []))[0],
    summary: found?.answer !== undefined,
    awaited: tests.some(({ row }) => row.section === 'jobs') ? undefined : awaited,
    tests: tests.map(({ row }) => row),
  }
}

export type ToolHead = NonNullable<ReturnType<typeof toolHead>>

const VERDICTS: Partial<Record<PerRight['verdict'], Verdict>> = {
  'less per right result': 'improves',
  'more per right result': 'worsens',
}

const RIGHTS = [
  ['cost', 'cost in dollars'],
  ['time', 'total time in ms'],
  ['tokens', 'all tokens'],
] as const

/** What one right result takes on both sides, as numbers that a cell can compare. */
function rightsOf(meta: Eval, arm: string, against: string) {
  const suite = suiteById(meta.suite)
  const entry = suite && caseOf(suite, meta.id, meta.tool)
  const pair = entry?.comparisons.find((one) => one.arm === arm && one.against === against)
  const values = pair?.perRight
  const joined = joinedOf(pair?.weighted)
  const rows = RIGHTS.flatMap(([key, metric]) => {
    const value = values?.[key]
    return value && value.verdict !== 'no data'
      ? [
          {
            key,
            metric,
            before: value.reference,
            after: value.candidate,
            interval: value.interval,
            verdict: VERDICTS[value.verdict],
          },
        ]
      : []
  })
  return rows.length > 0 || joined
    ? { rows, joined, dropped: values?.['cost']?.dropped ?? values?.['tokens']?.dropped ?? 0 }
    : undefined
}

export type Rights = NonNullable<ReturnType<typeof rightsOf>>

/** One leading test with its measures and one point per job. */
function leadOf(id: string, tool: string, reason: Words) {
  const meta = evalOf(id, tool)
  if (!meta) return undefined
  const { series, brief, unit, count, base, main, deciding, use } = report(meta)
  const measure = series[0]?.find((entry) => entry.metric === main.lines[0]?.measures[deciding]?.metric)
  const own = measure?.sides.find((side) => side.arm === main.arm)
  return {
    id: meta.id,
    score: scoreOf(meta),
    reason,
    rights: rightsOf(meta, main.arm, base.arm),
    brief,
    unit,
    count,
    base,
    main,
    deciding,
    unused: use?.unused ? use.words : undefined,
    model: meta.model,
    jobs: own?.jobs,
    typical: own?.change?.typical,
    points: (measure?.rows ?? []).flatMap((row) => {
      const change = row.sides[main.arm]?.change
      return change === undefined ? [] : [{ item: row.item, change }]
    }),
  }
}

export type Lead = NonNullable<ReturnType<typeof leadOf>>

/** What a test counted against the work without the tool; a simpler option is said apart from it. */
function reasonOf(suite: Suite, id: string, tool: string, otherwise: Words): Words {
  const candidate = candidatesOf(suite).find(({ group }) => group.id === id && group.tool === tool)
  if (!candidate) return otherwise
  const { versus, simple: _simple, ...facts } = judged(candidate).facts
  return sentenceOf(versus ? Object.assign(facts, { state: versus.state }) : facts)
}

/**
 * Every test in which an AI did whole jobs, the one in front first, and then one test of single steps; without such
 * jobs, the test that the list of all tools answers with.
 */
export function toolSummary(suiteId: string, tool: string) {
  const suite = suiteById(suiteId)
  const found = suite && testsOf(suite, tool)
  const answer = found?.answer
  const entry: Entry | undefined = entries().find((listed) => listed.tool === tool)
  if (!suite || !found || !answer || !entry) return undefined
  const block = (id: string) => leadOf(id, tool, reasonOf(suite, id, tool, answer.sentence))
  const jobs = found.tests.filter(({ row }) => row.section === 'jobs')
  const single =
    jobs.length > 0 ? found.tests.find(({ row }) => row.section !== 'jobs' && !row.command) : undefined
  const shown = jobs.length > 0 ? jobs.concat(single ?? []).map(({ row }) => row.id) : [answer.eval.id]
  const [lead, ...others] = shown.flatMap((id) => block(id) ?? [])
  return lead && { lead, others, commands: found.commands, entry, listed: answer.eval.id }
}

export type ToolSummary = NonNullable<ReturnType<typeof toolSummary>>

type Series = ReturnType<typeof report>['series'][number]

/** Seven digits are more than any page prints, and an empty change says nothing; both only make the page heavier. */
const lightSide = ({ value, change }: { value?: number; change?: number }) =>
  Object.assign(
    value === undefined ? {} : { value: Number(value.toPrecision(7)) },
    change === undefined ? {} : { change },
  )

const lighter = (series: Series): Series =>
  series.map((measure) =>
    Object.assign({}, measure, {
      rows: measure.rows.map((row) =>
        Object.assign({}, row, {
          sides: Object.fromEntries(Object.entries(row.sides).map(([arm, side]) => [arm, lightSide(side)])),
        }),
      ),
    }),
  )

/** One test with everything to judge it, only when it belongs to the tool. */
export function toolTest(suiteId: string, tool: string, id: string) {
  const meta = evalOf(id, tool)
  if (!meta || meta.suite !== suiteId || meta.tool !== tool) return undefined
  const { sides: _sides, perRight: _perRight, versus: _versus, detail: _detail, ...test } = report(meta)
  const score = scoreOf(meta)
  return Object.assign(test, {
    score,
    five: score?.card.model === false ? fiveOfTest(id, tool) : undefined,
    series: test.series.map(lighter),
    rights: rightsOf(meta, test.main.arm, test.base.arm),
  })
}

export type OpenedTest = NonNullable<ReturnType<typeof toolTest>>

type Asked = { params: { suite: string; tool: string }; request: Request }

/** A tool that waits for its first result has one page, and every other address of it leads there. */
export function notHere({ params: { suite, tool }, request }: Asked): never {
  if (!toolHead(suite, tool)?.awaited || leadTest(suite, tool)) throw data(null, { status: 404 })
  throw redirect(`${languageOf(new URL(request.url).pathname).prefix}/${suite}/${tool}`)
}

/** The test that opens first in the list of a tool. */
export function leadTest(suiteId: string, tool: string): string | undefined {
  const suite = suiteById(suiteId)
  return suite && testsOf(suite, tool)?.lead
}

export type Fallen = { item: string; href?: string; before: string; after: string }

const itemHref = (suite: Suite, entry: Case, item: Item): string | undefined =>
  Object.keys(item.texts).length > 0 ? `/${suite.id}/${entry.tool}/${entry.id}/${item.slug}` : undefined

type Passed = { passed: number; total: number }

/** How much of one item was right on one side: its details when a program counted them, else its main check. */
function passedOf(item: Item, arm: string, reference: string, check?: string): Passed | undefined {
  if (item.facts) {
    const kept = arm === reference ? item.facts.wanted : item.facts.arms[arm]
    return kept === undefined ? undefined : { passed: kept, total: item.facts.wanted }
  }
  return (item.outcomes[check ?? ''] ?? Object.values(item.outcomes)[0])?.[arm]
}

const qualityOf = (side?: LedgerSide): PassRate | undefined => side?.lines[0]?.quality

const rate = ({ passed, total }: Passed): number => (total > 0 ? passed / total : 0)

/** What every other check of the same test counted on both sides. */
function apartOf({ standings }: Case, sides: (LedgerSide | undefined)[], check?: string) {
  const [before, after] = sides.map((side) => standings.find(({ arm }) => arm === side?.arm)?.quality)
  if (!before || !after) return []
  return Object.entries(before).flatMap(([name, first]) => {
    const second = after[name]
    return name !== check && second ? [{ name, before: first, after: second }] : []
  })
}

/** How one test checks that the work is right, what each side passed and the items that got worse. */
function checkOf(suite: Suite, { base, main, entry, row }: ReturnType<typeof sidesOf> & { entry: Case }) {
  const check = main?.lines[0]?.qualityName
  const pairs = entry.items.flatMap((item) => {
    const before = base && passedOf(item, base.arm, base.arm, check)
    const after = base && main && passedOf(item, main.arm, base.arm, check)
    return before && after ? [{ item, before, after, gap: rate(after) - rate(before) }] : []
  })
  const fallen = pairs.filter((pair) => pair.gap < 0).toSorted((a, b) => a.gap - b.gap)
  return {
    id: row.id,
    judge: entry.harness.judge ? words(entry.harness.judge) : undefined,
    counts: entry.harness.quality ? words(entry.harness.quality) : undefined,
    check: briefFor(entry.id, entry.tool)?.check,
    before: qualityOf(base),
    after: qualityOf(main),
    apart: apartOf(entry, [base, main], check),
    worst: base && main && worstOf(entry.comparisons, [base.arm, main.arm], check),
    better: pairs.filter((pair) => pair.gap > 0).length,
    same: pairs.filter((pair) => pair.gap === 0).length,
    fallen: fallen.map(({ item, before, after }): Fallen => ({
      item: item.title ?? item.id,
      href: itemHref(suite, entry, item),
      before: `${before.passed}/${before.total}`,
      after: `${after.passed}/${after.total}`,
    })),
  }
}

export type Check = ReturnType<typeof checkOf>

/** The check of every test of a tool. */
export function toolQuality(suiteId: string, tool: string): Check[] | undefined {
  const suite = suiteById(suiteId)
  const found = suite && testsOf(suite, tool)
  return found && suite && found.tests.map((test) => checkOf(suite, test))
}

/** One measure of every test that has it, both sides with their spread. */
export function toolNumbers(suiteId: string, tool: string) {
  const suite = suiteById(suiteId)
  const found = suite && testsOf(suite, tool)
  if (!found) return undefined
  const tests = found.tests.map((test) => {
    const part = test.main?.lines[0]?.part
    return Object.assign({ series: seriesOf(test.row.id, part && part === 'checked', tool) }, test)
  })
  return METRIC_COLUMNS.flatMap((column) => {
    const rows = tests.flatMap(({ base, main, row, series }) => {
      const metric = main?.lines[0]?.measures[column]?.metric
      const measure = series.find((entry) => entry.metric === metric)
      const [first, second] = [base, main].map((side) =>
        measure?.sides.find((entry) => entry.arm === side?.arm),
      )
      return measure && first?.spread && second?.spread
        ? [
            {
              id: row.id,
              metric: measure.metric,
              better: measure.better,
              verdict: second.change?.verdict,
              interval: second.change?.interval,
              before: first.spread,
              after: second.spread,
            },
          ]
        : []
    })
    return rows.length > 0 ? [{ column, rows }] : []
  })
}

export type ToolNumbers = NonNullable<ReturnType<typeof toolNumbers>>

const summed = new Map<string, { changed: number; bytes: number; sha256: string }>()

/** The size and the checksum of a file, which is read again only after it changed. */
function sumOf(file: string): { bytes: number; sha256: string } {
  const { mtimeMs: changed, size } = statSync(file)
  const known = summed.get(file)
  if (known?.changed === changed && known.bytes === size) return known
  const bytes = readFileSync(file)
  const sum = { changed, bytes: bytes.length, sha256: createHash('sha256').update(bytes).digest('hex') }
  summed.set(file, sum)
  return sum
}

function fileOf(path: string, url: string) {
  try {
    const { bytes, sha256 } = sumOf(join(dataRoot(), path))
    return { path, url, bytes, sha256 }
  } catch {
    return { path, url }
  }
}

/** The jobs whose work the repository keeps, each with the folder of the side without and of the side with the tool. */
function keptJobs(entry: Case, folders: Folders, arms: string[]) {
  const prefix = sharedPrefix(entry.items.map(({ id }) => id))
  return entry.items.flatMap(({ id }) => {
    const sides = arms.map((arm) => ({ arm, url: folders[id]?.[arm] }))
    return sides.some(({ url }) => url) ? [{ job: jobName(id, undefined, prefix).job, sides }] : []
  })
}

/** What a reader needs to check one test alone: files, inputs, raw texts, commands and limits. */
export function toolProof(suiteId: string, tool: string, id: string) {
  const suite = suiteById(suiteId)
  const meta = evalOf(id, tool)
  const entry = suite && caseOf(suite, id, tool)
  if (!suite || !entry || !meta || meta.suite !== suiteId || meta.tool !== tool) return undefined
  const { base, main, row } = sidesOf(suite, entry)
  const { result, case: setup, report: summary } = meta.files
  const said = meta.limits ? words(meta.limits) : undefined
  const work = workOf(suite, entry)
  return {
    id,
    name: row.name,
    limits: said && {
      en: withSideNames(suite, said.en, 'en'),
      'pt-br': withSideNames(suite, said['pt-br'], 'pt-br'),
    },
    independent: meta.independentItems ? words(meta.independentItems) : undefined,
    status: meta.status,
    needs: meta.needs,
    replay: meta.replay,
    work: work && {
      words: work.words,
      record: work.record?.url,
      jobs: keptJobs(
        entry,
        work.folders,
        [base, main].flatMap((side) => side?.arm ?? []),
      ),
    },
    files: [result, setup, summary, work?.record].flatMap((file) =>
      file ? [fileOf(file.path, file.url)] : [],
    ),
    inputs: entry.inputs,
    texts: entry.items.flatMap((item) => {
      const href = itemHref(suite, entry, item)
      const sides = [base, main].flatMap((side) => {
        const refs = side && item.texts[side.arm]
        return side && refs?.length
          ? [
              {
                arm: side.arm,
                characters: refs.reduce((sum, ref) => sum + (ref.characters ?? 0), 0),
                sha256: refs[0]?.sha256,
                published: refs.every(({ file }) => file !== undefined),
              },
            ]
          : []
      })
      return href && sides.length > 0 ? [{ item: item.title ?? item.id, href, sides }] : []
    }),
  }
}

export type Proof = NonNullable<ReturnType<typeof toolProof>>

/** One item with both published texts, its place in the test and the names of the sides. */
export function toolItem(suiteId: string, tool: string, id: string, slug: string) {
  const suite = suiteById(suiteId)
  const entry = suite && caseOf(suite, id, tool)
  const view = itemView(suiteId, tool, id, slug)
  if (!suite || !entry || !view) return undefined
  const { main, row } = sidesOf(suite, entry)
  const published = entry.items.filter((item) => Object.keys(item.texts).length > 0)
  return {
    view,
    name: row.name,
    first: main?.arm ?? '',
    position: published.findIndex((item) => item.slug === slug) + 1,
    count: published.length,
    labels: Object.fromEntries(entry.arms.map(({ name }) => [name, labelOf(suite, entry, name)])),
  }
}

export type ToolItem = NonNullable<ReturnType<typeof toolItem>>
