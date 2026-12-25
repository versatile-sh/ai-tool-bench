import { choiceTable } from '../../../src/data/choices.server.ts'
import { NAMED_LOSS, type Choice } from '../../../src/data/choices.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { evalOf } from '../../../src/data/evals.server.ts'
import type { FirstPart } from '../../../src/data/first-part.ts'
import { labelOf } from '../../../src/data/labels.ts'
import type { Case } from '../../../src/data/model.ts'
import { modelName } from '../../../src/data/model-name.ts'
import type { Proof } from '../../../src/data/proofs.ts'
import { report } from '../../../src/data/report.server.ts'
import { METRICS, type Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import { toneOf, type Tone } from '../../../src/data/tone.ts'
import { timeOf } from '../../../src/data/time.ts'
import { mainMetric } from '../../../src/data/tools.ts'
import { JOBS } from '../../../src/i18n/asked.ts'
import { suiteById, type Suite } from '../../../src/suites.ts'
import type { Painted } from '../../kit/painted.ts'
import { HOW_WORDS, lostParts } from '../best/words.ts'
import { entries } from '../results/list.server.ts'
import { answerOfSide, briefScoreOf, scoreOf } from '../score/data.server.ts'
import { jobOf } from '../score/job-cells.tsx'
import { toolHead, type TestRow, type ToolHead } from '../tool/data.server.ts'
import { adviceOf, type Advice, type Fact } from './advice.ts'
import { extremes, stripOf, type Point, type Strip } from './strip.ts'
import { NOTHING, WAY_NAMES, waysOf, type Way } from './ways.ts'

/** A test as the summary names it, with the place where all of it stands. */
type Place = { id: string; name: Words; href: string }

/** What one test answers, in the words that its own page uses. */
export type Said = Place & {
  answer?: Answer
  kept: Words
  first?: FirstPart
  /** Said in place of an answer when the tool was installed and never used. */
  unused?: Words
}

export type NamedWay = Way & {
  name: Words
  /** What the way starts from, where that needs a word. */
  note?: Words
}

/** The ways that did the same jobs in one recording. */
export type Side = Place & {
  /** An AI did whole jobs, so the bar is a price; otherwise it is the length of a text. */
  whole: boolean
  list: NamedWay[]
  winner?: string
  /** The recording is a first part, so a winner may still come. */
  open?: boolean
  count: number
  waits?: boolean
}

/** A test with whole jobs: one dot for each of them. */
export type Jobs = Said & {
  strip: Strip
  typical?: number
  tone?: Tone
  count: number
  model?: string
  ends?: [best: Point, worst: Point]
}

/** A test that compares what there is to read. */
export type Text = Said & { command?: Painted; change: number; tone?: Tone; lost: number }

export type Digest = {
  suite: string
  tool: string
  name: string
  answers: Said[]
  sides: Side[]
  jobs: Jobs[]
  texts: Text[]
  commands: Text[]
  advice: Advice
}

const both = (say: (language: 'en' | 'pt-br') => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

const FACTS: Words = { en: 'facts', 'pt-br': 'fatos' }

/** Which way the number went, whatever became of the quality: the advice says that in words of its own. */
const wayOf = ({ proven, change }: Answer): Fact['tone'] =>
  !proven || isSlight(change) ? undefined : change > 0 ? 'bad' : 'good'

type Test = { row: TestRow; entry: Case; place: Place }

function saidOf({ row, place }: Test, tool: string): Said {
  const score = briefScoreOf(row.id, tool)
  return {
    ...place,
    answer: score?.answer,
    kept: score?.task?.kept ?? FACTS,
    first: score?.first,
    unused: score?.unused,
  }
}

const NO_NOTE = new Set(['no-tool', 'agent-alone', 'raw'])

/** The ways of one recording with their names; nothing where the tool stands alone against nothing. */
function sideOf({ row, entry, place }: Test, { tool, name }: ToolHead, suite: Suite): Side[] {
  const meta = evalOf(row.id, tool)
  if (!meta || row.unused) return []
  const { base, main } = report(meta)
  const whole = row.section === 'jobs'
  const metric = whole ? METRICS.price : mainMetric(entry)?.name
  if (!metric) return []
  const time = whole ? timeOf(entry) : undefined
  const { list, winner } = waysOf(entry, {
    base: base.arm,
    tool: main.arm,
    metric,
    time: time?.metric,
    check: main.lines[0]?.qualityName,
    toneOf: (arm) =>
      toneOf(arm === main.arm ? briefScoreOf(row.id, tool)?.answer : answerOfSide(meta, arm)).tone,
  })
  if (list.length < 2) return []
  const nameOf = ({ arm, role }: Way): Words =>
    role === 'nothing'
      ? NOTHING
      : role === 'tool'
        ? { en: name, 'pt-br': name }
        : (WAY_NAMES[arm] ?? labelOf(suite, entry, arm))
  return [
    {
      ...place,
      whole,
      winner,
      ...(briefScoreOf(row.id, tool)?.first && { open: true }),
      count: entry.items.length,
      waits: time?.id === 'wait',
      list: list.map((way) =>
        Object.assign({}, way, {
          name: nameOf(way),
          missing: missingIn(row.id, way),
          note: way.role === 'nothing' && !NO_NOTE.has(way.arm) ? labelOf(suite, entry, way.arm) : undefined,
        }),
      ),
    },
  ]
}

/** What a job is called: the library or file it is about, after what was asked of it where a test asks several things. */
const pointOf = (proof: Proof): Point => {
  const asks = proof.asks === undefined ? undefined : JOBS[proof.asks]
  const job = proof.job.replace(/-\d$/, '')
  const tone = jobOf('en', 'price', proof)?.tone
  return {
    name: both((language) => (asks ? `${asks[language]} \u00b7 ${job}` : job)),
    change: proof.change,
    ...((tone === 'good' || tone === 'bad') && { tone }),
  }
}

function jobsOf(test: Test, tool: string, sides: Side[]): Jobs[] {
  const meta = evalOf(test.row.id, tool)
  const score = meta && scoreOf(meta)
  const points = (score?.proofs ?? []).map(pointOf)
  const typical = score?.answer?.typical
  const strip = stripOf(points, typical)
  if (!meta || !score || !strip) return []
  const own = sides.find(({ id }) => id === test.row.id)?.list.find(({ role }) => role === 'tool')
  return [
    {
      ...saidOf(test, tool),
      strip,
      typical,
      tone: own?.tone ?? toneOf(score.answer).tone,
      count: points.length,
      model: meta.model && modelName(meta.model),
      ends: extremes(points),
    },
  ]
}

function textOf(test: Test, tool: string): Text[] {
  const said = saidOf(test, tool)
  const { answer } = said
  if (!answer) return []
  const { command } = test.row
  const { change, loss: lost = 0 } = answer
  return [
    {
      ...said,
      ...(command && { command }),
      change,
      tone: toneOf(answer).tone,
      lost,
    },
  ]
}

/** Shorter with nothing lost first, then shorter with a small loss, then the rest. */
const rankOf = ({ tone, lost }: Text): number => (tone === 'good' ? (lost > 0 ? 1 : 0) : 2)

const bestFirst = (texts: Text[]): Text[] =>
  texts.toSorted((a, b) => rankOf(a) - rankOf(b) || (rankOf(a) === 1 ? a.lost - b.lost : a.change - b.change))

/** The choices of the benchmark about a tool. The function of a recording comes from them when they all name the same. */
function chosen(tool: string) {
  const own = (choiceTable()?.choices ?? []).filter((one) => one.tool === tool)
  const named = [...new Set(own.flatMap(({ job }) => job ?? []))]
  return {
    of: (test: string): Choice | undefined => own.find((one) => one.test === test),
    only: named.length === 1 ? named[0] : undefined,
  }
}

/** What a way leaves out of the text of a recording, as the table of the best choices names it. */
function missingIn(test: string, { role }: Way): Words | undefined {
  const table = choiceTable()
  const own = role === 'tool' ? table?.choices : role === 'simpler' ? table?.plain : undefined
  const named = own?.find((one) => one.named?.test === test)?.named
  return named && both((language) => lostParts(language, named.parts))
}

/** How the text came to the AI, for recordings of which the table of the best choices does not say it. */
const HOW: Record<string, Words> = {
  'work-esbuild-paste': { en: 'with the code pasted in', 'pt-br': 'com o código colado' },
  'work-toon': { en: 'with the file pasted in', 'pt-br': 'com o arquivo colado' },
}

/** The kind of work of a test, for a tool whose other test of whole jobs may say something else. */
const WHEN: Record<string, Words> = {
  'work-esbuild-repo': { en: 'the AI works inside the project', 'pt-br': 'a IA trabalha dentro do projeto' },
}

const ALLOWED = new Set(['proven', NAMED_LOSS, 'candidate'])

function factsOf(tests: Test[], sides: Side[], tool: string): Fact[] {
  const { of, only } = chosen(tool)
  return tests.flatMap(({ row }): Fact[] => {
    const { answer } = row
    if (!answer || row.unused) return []
    const whole = row.section === 'jobs'
    const choice = of(row.id)
    const list = sides.find(({ id }) => id === row.id)
    const simpler = list?.list.find(({ role }) => role === 'simpler')
    return [
      {
        job: choice?.job ?? only,
        whole,
        change: answer.change,
        tone: wayOf(answer),
        loses: answer.lost || answer.failed,
        doubt: answer.doubt,
        first: answer.early,
        pairs: whole ? list?.list[0]?.right?.total : undefined,
        allowed: choice !== undefined && ALLOWED.has(choice.reason),
        missing: list?.list.find(({ role }) => role === 'tool')?.missing,
        how: HOW[row.id] ?? HOW_WORDS[row.id],
        when: WHEN[row.id],
        ...(answer.simpler && simpler && { simpler: { name: simpler.name, better: answer.simpler.more } }),
      },
    ]
  })
}

/** The page of a tool in short: what it answers, what pays most, its tests at a glance and when to use it. */
export function digestOf(suiteId: string, tool: string): Digest | undefined {
  const suite = suiteById(suiteId)
  const head = toolHead(suiteId, tool)
  if (!suite || !head || !entries().some((listed) => listed.tool === tool)) return undefined
  const tests = head.tests.flatMap((row): Test[] => {
    const entry = caseOf(suite, row.id, tool)
    return entry
      ? [{ row, entry, place: { id: row.id, name: row.name, href: `/${suiteId}/${tool}/tests/${row.id}` } }]
      : []
  })
  const whole = tests.filter(({ row }) => row.section === 'jobs')
  const texts = tests.filter(({ row }) => row.section !== 'jobs')
  const leading = whole.length > 0 ? whole : texts.slice(0, 1)
  const sides = leading.flatMap((test) => sideOf(test, head, suite))
  const lines = texts.flatMap((test) => textOf(test, tool))
  return {
    suite: suiteId,
    tool,
    name: head.name,
    answers: leading.map((test) => saidOf(test, tool)),
    sides,
    jobs: whole.flatMap((test) => jobsOf(test, tool, sides)),
    texts: bestFirst(lines.filter(({ command }) => !command)),
    commands: bestFirst(lines.filter(({ command }) => command)),
    advice: adviceOf(factsOf(tests, sides, tool)),
  }
}
