import { briefScoreOf } from '../../app/components/score/data.server.ts'
import { NAMES, reasonOf } from '../../app/components/score/words.ts'
import { toolProof } from '../../app/components/tool/data.server.ts'
import { briefFor } from '../data/briefs.server.ts'
import { evalOf, type Eval } from '../data/evals.server.ts'
import { labelOf } from '../data/labels.ts'
import { jobName, labelled, sharedPrefix, typed } from '../data/proofs.ts'
import { MEASURES } from '../data/measures.ts'
import type { Case, Comparison, Item, Paired, Pass, PerRight, Role } from '../data/model.ts'
import { stretches } from '../data/scorecard.ts'
import { releaseOf } from '../data/release.ts'
import { report } from '../data/report.server.ts'
import type { Words } from '../data/status.ts'
import { caseOf } from '../data/store.server.ts'
import { workOf, type Folders, type Work } from '../data/work.server.ts'
import { TASKS } from '../i18n/asked.ts'
import { suiteById, type Suite } from '../suites.ts'
import { promisesOf, worstJob } from './failures.server.ts'
import { headOf } from './head.server.ts'
import { full, pagesOf } from './origin.ts'
import { absent, both, type Absent } from './say.ts'
import { simplerWays } from './simpler.server.ts'
import { MEASURE_NAMES, modelOf, NO_AI, summaryOf, timeOf } from './summary.server.ts'
import {
  factsOf,
  keptByKind,
  NO_FACTS,
  NO_TYPICAL,
  NOTHING,
  oneByOne,
  tenth,
  valuesOf,
  type Values,
} from './sums.ts'
import { verdictOf } from './verdict.server.ts'

const ROLES: Record<Role, string> = { baseline: 'without', control: 'simple-way', candidate: 'tool' }

const NO_RANGE = absent(
  'Too few independent examples for a range.',
  'Poucos exemplos independentes para uma faixa.',
)
const ONLY_TOTALS = absent(
  'In most examples both sides have none of it, so only the totals say something.',
  'Na maioria dos exemplos os dois lados não têm nada disso, então só os totais dizem algo.',
)
const NOT_REPEATED = absent(
  'Only the main measure is judged again with one example left out at a time.',
  'Só a medida principal é julgada de novo tirando um exemplo por vez.',
)

/** Why a measure has no change and no count of the examples that moved. */
const missingOf = ({ n, silent }: Paired) =>
  n === 0 ? NOTHING : silent === 'no verdict' ? ONLY_TOTALS : undefined

/** One measure of one side against another, over all examples. */
const pairOf = (measure: string, pair: Paired, values: Values) => {
  const missing = missingOf(pair)
  const none = missing ?? NO_TYPICAL
  return Object.assign(
    {
      measure,
      examples: pair.n,
      left_out: pair.dropped,
      without_total: pair.referenceTotal ?? none,
      with_total: pair.candidateTotal ?? none,
      change_pct: pair.totalChange ?? none,
      verdict: pair.silent ?? pair.verdict,
    },
    oneByOne(values),
    {
      independent_examples: pair.independent ?? pair.n,
      typical_change_pct: pair.typicalChange ?? none,
      typical_range_pct: pair.interval ?? missing ?? NO_RANGE,
      independent_better: pair.better ?? none,
      independent_same: pair.equal ?? none,
      independent_worse: pair.worse ?? none,
      holds_without_any_one: pair.stress?.robust ?? NOT_REPEATED,
    },
  )
}

const passOf = ({ passed, total, pct }: Pass) => ({ passed, of: total, pct })

const NO_RIGHT = absent(
  'No job came out right on both sides, or nobody checked the jobs.',
  'Nenhuma tarefa saiu certa nos dois lados, ou ninguém conferiu as tarefas.',
)

const PER_RIGHT: Record<string, string> = { cost: 'dollars', time: 'ms', tokens: 'tokens' }

/** What one right job takes on each side, with the jobs that failed paid as well. */
const perRightOf = (values: Record<string, PerRight>) =>
  Object.entries(values).map(([measure, value]) => ({
    measure,
    unit: PER_RIGHT[measure] ?? 'count',
    without: value.reference ?? NO_RIGHT,
    with: value.candidate ?? NO_RIGHT,
    change_pct: value.change ?? NO_RIGHT,
    typical_range_pct: value.interval ?? NO_RANGE,
    verdict: value.verdict,
  }))

const resultOf = ({ items }: Case, comparison: Comparison, main: string) => {
  const { arm, against, perRight } = comparison
  const measuresOf = (metrics: Comparison['metrics'], some: Item[]) =>
    Object.entries(metrics).map(([measure, pair]) =>
      pairOf(measure, pair, valuesOf(some, measure, arm, against)),
    )
  return Object.assign(
    {
      side: arm,
      against,
      main: arm === main,
      state: comparison.state ?? 'no-data',
      facts: comparison.facts ? factsOf(comparison.facts, keptByKind(items, arm)) : NO_FACTS,
      checks: comparison.outcomes.map((check) => ({
        check: check.name,
        without: passOf(check.reference),
        with: passOf(check.candidate),
        verdict: check.silent ?? check.verdict,
      })),
      measures: measuresOf(comparison.metrics, items),
      groups: comparison.groups.map((group) => ({
        group: group.name,
        facts: group.facts ? factsOf(group.facts) : NO_FACTS,
        measures: measuresOf(
          group.metrics,
          items.filter((item) => item.group === group.name),
        ),
      })),
    },
    perRight && { per_right_job: perRightOf(perRight) },
  )
}

/** The side that speaks for the tool first, and against the work without it before a simpler way. */
const inOrder = ({ comparisons }: Case, base: string, main: string): Comparison[] => {
  const place = ({ arm, against }: Comparison): number => Number(arm !== main) * 2 + Number(against !== base)
  return comparisons.toSorted((a, b) => place(a) - place(b))
}

const changeOf = (before: number | undefined, after: number | undefined): number | undefined =>
  before && after !== undefined ? tenth((after / before - 1) * 100) : undefined

const sizeOf = (
  before: number | undefined,
  after: number | undefined,
): 'less' | 'same' | 'more' | undefined =>
  before === undefined || after === undefined
    ? undefined
    : after < before
      ? 'less'
      : after > before
        ? 'more'
        : 'same'

/** How one example ended: its size against the one without the tool, and whether a fact is gone. */
function stateOf(item: Item, arm: string, base: string, main: string): string {
  const size = sizeOf(item.metrics[main]?.[base], item.metrics[main]?.[arm]) ?? 'not-compared'
  const [kept, before] = [item.facts?.arms[arm], item.facts?.arms[base]]
  if (kept === undefined || before === undefined) return size
  return `${size}-${kept < before ? 'facts-lost' : 'facts-kept'}`
}

type Setting = { suite: Suite; entry: Case; base: string; measure: string; folders: Folders }

function sideOfItem({ suite, entry, base, measure, folders }: Setting, item: Item, arm: string) {
  const work = folders[item.id]?.[arm]
  const values = Object.fromEntries(
    Object.entries(item.metrics).flatMap(([name, byArm]) =>
      byArm[arm] === undefined ? [] : [[name, byArm[arm]]],
    ),
  )
  const refs = item.texts[arm] ?? []
  const withheld = refs.find((ref) => ref.withheld)?.withheld
  const checks = Object.entries(item.outcomes).flatMap(([check, byArm]) => {
    const found = byArm[arm]
    return found ? [{ check, passed: found.passed, of: found.total }] : []
  })
  const change = changeOf(item.metrics[measure]?.[base], item.metrics[measure]?.[arm])
  const lost = Object.entries(item.facts?.kinds ?? {}).flatMap(([kind, { wanted, arms }]) => {
    const gone = wanted - (arms[arm] ?? wanted)
    return gone > 0 ? [{ kind, lost: gone, of: wanted }] : []
  })
  return Object.assign(
    { side: arm },
    item.commands[arm] && { command: item.commands[arm] },
    Object.keys(values).length > 0 && { values },
    arm !== base && change !== undefined && { change_pct: change },
    item.facts?.arms[arm] !== undefined && { facts_kept: item.facts.arms[arm] },
    lost.length > 0 && { facts_lost: lost },
    checks.length > 0 && { checks },
    arm !== base && { state: stateOf(item, arm, base, measure) },
    work && { work },
    withheld
      ? { output: { not_published: withheld } }
      : refs.length > 0 && {
          output: full(`/${suite.id}/${entry.tool}/${entry.id}/${item.slug}/raw/${arm}`),
        },
  )
}

function exampleOf(setting: Setting, item: Item, name: string) {
  const { suite, entry, base } = setting
  const others = entry.arms.map((arm) => arm.name).filter((arm) => arm !== base)
  return Object.assign(
    { id: item.id, name, family: item.family ?? item.id },
    item.group && { group: item.group },
    item.note && { note: item.note },
    Object.keys(item.texts).length > 0 && {
      page: full(`/${suite.id}/${entry.tool}/${entry.id}/${item.slug}`),
    },
    item.facts && { facts_wanted: item.facts.wanted },
    { without: sideOfItem(setting, item, base), with: others.map((arm) => sideOfItem(setting, item, arm)) },
  )
}

const NO_COMMAND = absent(
  'The result holds no command for each example. The case file says how both sides ran.',
  'O resultado não guarda um comando por exemplo. O arquivo do caso diz como os dois lados rodaram.',
)

/** What ran on the first example that has a command on both sides, as a person types it. */
function commandsOf({ items }: Case, base: string, main: string) {
  const [first] = items.flatMap(({ commands }) => {
    const [without, own] = [commands[base], commands[main]]
    return without && own ? [{ without: typed(without).command, with: typed(own).command }] : []
  })
  return first ?? NO_COMMAND
}

/** The names of the examples in their order, as the rows on the page have them. */
function namesOf({ items }: Case, base: string, model: boolean): string[] {
  const { rows } = labelled(items.map(({ commands }) => (model ? undefined : commands[base])))
  const prefix = model ? sharedPrefix(items.map(({ id }) => id)) : ''
  return items.map(({ id, title }, index) => rows[index]?.job ?? title ?? jobName(id, undefined, prefix).job)
}

type Left = { field: string; why: Words }

/** The fields that no example of this test has, each with the reason. */
function leftOutOf({ items }: Case, work: Work | undefined): Left[] {
  const none = (has: (item: Item) => boolean): boolean => !items.some(has)
  return [
    ...(none(({ texts }) => Object.keys(texts).length > 0)
      ? [{ field: 'output', why: work?.words ?? NO_FACTS.not_measured }]
      : []),
    ...(none(({ commands }) => Object.keys(commands).length > 0)
      ? [{ field: 'command', why: NO_COMMAND.not_measured }]
      : []),
    ...(none(({ facts }) => facts !== undefined)
      ? [{ field: 'facts_kept', why: NO_FACTS.not_measured }]
      : []),
  ]
}

export const NO_DATE = absent(
  'The result does not record the day of the run. Every input is pinned, so the command under repeat gives the same numbers on any day.',
  'O resultado não guarda o dia em que rodou. Tudo o que entra tem versão fixa, então o comando em repeat dá os mesmos números em qualquer dia.',
)
const NO_NEWEST = absent(
  'The case does not say which release was the newest one.',
  'O caso não diz qual era a versão mais nova.',
)
const NO_VERSION = absent(
  'The tested tool has no version number.',
  'A ferramenta testada não tem número de versão.',
)

const VERDICT_ONLY = absent(
  'The test has no right or wrong of its own; the answer says what it compares.',
  'O teste não tem um certo ou errado próprio; a resposta diz o que ele compara.',
)

/** The measures of an AI at work that this test has no number for, with the reason that its page gives. */
export function notMeasured(test: string, tool: string): { measure: string; name: Words; why: Words }[] {
  const rows = briefScoreOf(test, tool)?.card.rows ?? []
  return stretches(rows).flatMap((stretch) =>
    'ids' in stretch
      ? stretch.ids.map((id) => ({
          measure: MEASURE_NAMES[id],
          name: NAMES[id],
          why: both((language) => reasonOf(language, stretch.why, stretch.ids)),
        }))
      : [],
  )
}

export const NO_PUBLIC_VERSION = absent(
  'The tested program is not released yet.',
  'O programa testado ainda não foi lançado.',
)

export function versionsOf(entry: Case) {
  const { tested, newest, unreleased, against } = releaseOf(entry)
  if (unreleased) return { tested: NO_PUBLIC_VERSION, newest: NO_PUBLIC_VERSION }
  return Object.assign(
    { tested: tested ?? NO_VERSION, newest: newest ?? NO_NEWEST },
    against && {
      against: {
        name: against.name,
        tested: against.tested ?? NO_VERSION,
        newest: against.newest ?? NO_NEWEST,
      },
    },
  )
}

const EVERY_EXAMPLE = absent(
  'No AI decided here whether to use the tool: it ran on every example.',
  'Nenhuma IA decidiu aqui se usava a ferramenta: ela rodou em todos os exemplos.',
)

export type Usage = Absent | { sentence: Words } | { used: number; of: number; sentence: Words }

/** In how many sessions the AI used the tool, in the words of the page. */
export function usageOf({ meta }: Pick<Known, 'meta'>): Usage {
  const { use, main } = report(meta)
  if (!use) return EVERY_EXAMPLE
  const said = use.hardly ?? use.words
  if (main.pasted) return { sentence: said }
  const { toolRuns: runs } = main
  return runs ? { used: runs.used, of: runs.of, sentence: said } : { not_measured: said }
}

/** A test with a result: the site that it belongs to, its numbers and its names. */
export type Known = { suite: Suite; entry: Case; meta: Eval }

export function knownTest(tool: string, test: string): Known | undefined {
  const meta = evalOf(test, tool)
  const suite = meta && suiteById(meta.suite)
  const entry = suite && caseOf(suite, test, tool)
  return meta && suite && entry && meta.tool === tool ? { suite, entry, meta } : undefined
}

/** The numbers that stand for one test: its main side against the work without the tool. */
export function mainNumbers({ entry, meta }: Known) {
  const { base, main } = report(meta)
  const measure = entry.metrics.find(({ yesNo }) => !yesNo)
  const comparison = entry.comparisons.find(({ arm, against }) => arm === main.arm && against === base.arm)
  if (!measure || !comparison) return undefined
  const only = { ...comparison, metrics: { [measure.name]: comparison.metrics[measure.name]! } }
  const { side, against, state, facts, measures, groups } = resultOf(entry, only, main.arm)
  const own = groups.map(({ group, facts: held, measures: all }) => ({
    group,
    facts: held,
    measures: all.filter((one) => one.measure === measure.name),
  }))
  return Object.assign({ side, against, state, facts }, measures[0], own.length > 0 && { groups: own })
}

/** One test with everything it measured: the answer, both sides in total and every example. */
export function testFile(tool: string, test: string) {
  const known = knownTest(tool, test)
  const proof = known && toolProof(known.suite.id, tool, test)
  const brief = known && briefFor(test, tool)
  const score = briefScoreOf(test, tool)
  if (!known || !proof || !brief || !score) return undefined
  const { suite, entry, meta } = known
  const { base, main } = report(meta)
  const measures = entry.metrics.filter(({ yesNo }) => !yesNo)
  const work = workOf(suite, entry)
  const setting: Setting = {
    suite,
    entry,
    base: base.arm,
    measure: measures[0]?.name ?? '',
    folders: work?.folders ?? {},
  }
  const [repeat] = meta.replay
  const names = namesOf(entry, base.arm, Boolean(modelOf(meta)))
  const [worst, promises] = [worstJob(known), promisesOf(known)]
  return Object.assign(headOf('test'), {
    id: test,
    tool,
    name: brief.name,
    pages: pagesOf(meta.page),
    question: brief.question,
    how: brief.how,
    right_means: TASKS[test]?.right ?? VERDICT_ONLY,
    answer: Object.assign(verdictOf(test, tool), tool !== 'vxc' && { details: brief.shows }),
    ...(worst && { went_wrong: worst }),
    ...(promises && { promises }),
    use_of_the_tool: usageOf(known),
    stays_open: brief.open,
    version: versionsOf(entry),
    model: modelOf(meta) ?? NO_AI,
    date: meta.date ?? NO_DATE,
    examples_count: entry.items.length,
    independent_examples: new Set(entry.items.map(({ family, id }) => family ?? id)).size,
    main_measure: setting.measure,
    measures: measures.map(({ name, better }) => ({
      id: name,
      name: MEASURES[name]?.name ?? { en: name, 'pt-br': name },
      about: MEASURES[name]?.about ?? { en: name, 'pt-br': name },
      unit: MEASURES[name]?.unit ?? 'count',
      better,
    })),
    sides: entry.arms.map(({ name, role }) => ({
      id: name,
      name: labelOf(suite, entry, name),
      role: ROLES[role],
      main: name === main.arm,
    })),
    summary: summaryOf(score),
    time_of_a_job: timeOf(score),
    commands: commandsOf(entry, base.arm, main.arm),
    simpler_ways: simplerWays(known),
    results: inOrder(entry, base.arm, main.arm).map((comparison) => resultOf(entry, comparison, main.arm)),
    not_measured: notMeasured(test, tool),
    limits: proof.limits ?? absent('The case names no further limits.', 'O caso não cita outros limites.'),
    repeat: Object.assign(
      { command: repeat?.command ?? '', repository: suite.repository, needs: meta.needs },
      repeat?.note && { note: repeat.note },
    ),
    files: Object.assign(
      { result: meta.files.result.url, case: meta.files.case.url, report: meta.files.report.url },
      work?.record && { record: work.record.url },
    ),
    inputs: entry.inputs.map(({ name, url, pin, unreleased }) =>
      Object.assign({ name }, url && { url }, unreleased && { not_released_yet: true }, pin && { pin }),
    ),
    left_out_of_examples: leftOutOf(entry, work),
    examples: entry.items.map((item, index) => exampleOf(setting, item, names[index] ?? item.id)),
  })
}

export type TestFile = NonNullable<ReturnType<typeof testFile>>
