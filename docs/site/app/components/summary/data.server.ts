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
import type { Tested } from '../../../src/data/tested.ts'
import { toneOf, type Tone } from '../../../src/data/tone.ts'
import { timeOf } from '../../../src/data/time.ts'
import { mainMetric } from '../../../src/data/tools.ts'
import { JOBS } from '../../../src/i18n/asked.ts'
import { suiteById, type Suite } from '../../../src/suites.ts'
import type { Painted } from '../../figures/painted.ts'
import { HOW_WORDS, lostParts } from '../best/words.ts'
import { fiveOfTest } from '../five/data.server.ts'
import type { Five } from '../five/numbers.ts'
import { entries } from '../results/list.server.ts'
import { answerOfSide, briefScoreOf, scoreOf } from '../score/data.server.ts'
import { jobOf } from '../score/job-cells.tsx'
import { toolHead, type TestRow, type ToolHead } from '../tool/data.server.ts'
import { adviceOf, type Advice, type Fact } from './advice.ts'
import { extremes, stripOf, type Point, type Strip } from './strip.ts'
import { byQuestion, rightWays, type RightWay } from './right.ts'
import { NOTHING, WAY_NAMES, waysOf, type Role, type Way } from './ways.ts'

/** A test as the summary names it, with the place where all of it stands. */
type Place = { id: string; name: Words; href: string }

/** What one test answers, in the words that its own page uses. */
export type Said = Place & {
  answer?: Answer
  /** Said in place of the price, where the test asks for better work. */
  sought?: Plain
  /** What was asked of it and how much was tested, for the line under the answer. */
  task?: { items: Words }
  tested?: Tested
  kept: Words
  first?: FirstPart
  /** Said in place of an answer when the tool was installed and never used. */
  unused?: Words
  /** What the answers said that is false, where a look afterwards found more of it with the tool. */
  weak?: { without: Wrongs; own: Wrongs }
  /** The simpler ways that the tool is proven to beat, with how much less a job costs than with each. */
  over?: { name: Words; change: number }[]
}

/** The answers with something false beside the right value. */
export type Wrongs = { wrong: number; all: number }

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

type Plain = { title: Words; more: Words[] }

/** One test about remembering: how many jobs came out right on every side. */
export type Remembered = Place & {
  says: Words
  task?: { items: Words }
  tested?: Tested
  ways: (RightWay & { role: Role; name: Words })[]
}

export type Digest = {
  suite: string
  tool: string
  name: string
  /** What a tool that is there to remember answers, in place of the price of each of its tests. */
  plain?: Plain & { tests: Remembered[] }
  /** What two parts of one test say together, before what each says alone. */
  together?: Plain & { page: string }
  answers: Said[]
  /** The numbers of each leading test against nothing installed. */
  fives: { id: string; name: Words; five: Five }[]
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

/** The recordings in which a check that nobody had asked for speaks against the tool. */
const WEAK: Record<string, string> = { 'work-flavors-confirm': 'nothing false beside the answer' }

function weakOf({ row, entry }: Test, tool: string): Said['weak'] {
  const check = WEAK[row.id]
  const meta = check && evalOf(row.id, tool)
  if (!meta) return undefined
  const { base, main } = report(meta)
  const [without, own] = [base.arm, main.arm].map((arm) => {
    const found = entry.standings.find((one) => one.arm === arm)?.quality[check]
    return found && { wrong: found.total - found.passed, all: found.total }
  })
  return without && own && own.wrong > without.wrong ? { without, own } : undefined
}

/** Only where the tool is proven to beat every other way of the recording. */
function overOf(side?: Side): Said['over'] {
  const own = side?.list.find(({ role }) => role === 'tool')
  if (!side?.whole || !own || side.winner !== own.arm) return undefined
  const over = side.list.flatMap(({ role, name, each }) =>
    role === 'simpler' ? [{ name, change: 100 * (own.each / each - 1) }] : [],
  )
  return over.length > 0 ? over : undefined
}

function saidOf(test: Test, tool: string, side?: Side): Said {
  const { row, place } = test
  const score = briefScoreOf(row.id, tool)
  return {
    ...place,
    answer: score?.answer,
    sought: SOUGHT[row.id],
    task: score?.task && { items: score.task.items },
    tested: score?.tested,
    kept: score?.task?.kept ?? FACTS,
    first: score?.first,
    unused: score?.unused,
    weak: weakOf(test, tool),
    over: overOf(side),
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
  'work-flavors-confirm': { en: 'when the JSON is pasted in', 'pt-br': 'quando o JSON é colado' },
  'work-flavors-json': { en: 'when the JSON is pasted in', 'pt-br': 'quando o JSON é colado' },
  'work-toon': { en: 'when the JSON is pasted in', 'pt-br': 'quando o JSON é colado' },
}

/** How the text came to the AI in a recording whose saving holds for that way only. */
export const howOf = (test: string): Words | undefined => HOW[test] ?? HOW_WORDS[test]

/** The kind of work of a test, for a tool whose other test of whole jobs may say something else. */
const WHEN: Record<string, Words> = {
  'work-esbuild-repo': { en: 'the AI works inside the project', 'pt-br': 'a IA trabalha dentro do projeto' },
}

/** The answer to the main question of a tool that is there to remember, and its counts and its price under that. */
const PLAIN: Record<string, Plain> = {
  'ai-memory': {
    title: {
      en: 'It got more jobs right than the memory Claude Code already has, but on only 4 projects: too few to be sure.',
      'pt-br':
        'Acertou mais tarefas do que a memória que o Claude Code já tem, mas em só 4 projetos: poucos para ter certeza.',
    },
    more: [
      {
        en: 'When only the person had said what is needed, 20 of 20 jobs pass our hidden check, against 15 of 20 with the memory of Claude Code. When readers had to agree, too, it is 16 against 7.',
        'pt-br':
          'Quando só a pessoa tinha dito o que era preciso, 20 de 20 tarefas passam na nossa conferência escondida, contra 15 de 20 com a memória do Claude Code. Quando os leitores também precisavam concordar, são 16 contra 7.',
      },
      {
        en: 'Too few tests to say whether a job gets cheaper or more expensive.',
        'pt-br': 'Poucos testes para dizer se uma tarefa fica mais barata ou mais cara.',
      },
    ],
  },
}

/** A test in two parts, whose plan decides over both; no file of results has the numbers of the two together. */
const TOGETHER: Record<string, Plain & { page: string }> = {
  caveman: {
    title: {
      en: 'Faster, and nothing is proven about the price: in our newest test a session was typically 17.5% faster.',
      'pt-br':
        'Mais rápido, e nada está provado sobre o preço: no nosso teste mais novo uma sessão foi tipicamente 17,5% mais rápida.',
    },
    more: [
      {
        en: '163 of 192 jobs were right with caveman, and 165 without it. The test has two parts, short replies to questions and short replies while finishing a service. Its plan had not asked for the time over both parts, so that number has no verdict.',
        'pt-br':
          '163 de 192 tarefas saíram certas com o caveman, e 165 sem ele. O teste tem duas partes, respostas curtas a perguntas e respostas curtas ao terminar um serviço. O plano não tinha perguntado pelo tempo das duas partes juntas, então esse número não tem veredito.',
      },
    ],
    page: 'sessions/short-replies/README.md',
  },
}

/** The answer of a test that asks for better work and not for a saving, where a higher price is no reason against the tool. */
const SOUGHT: Record<string, Plain> = {
  holes: {
    title: {
      en: 'Repairs planted holes without a second request: 59 of 60 services had none left, against 3 of 60 without it.',
      'pt-br':
        'Conserta falhas plantadas sem um segundo pedido: 59 de 60 serviços ficaram sem nenhuma, contra 3 de 60 sem ele.',
    },
    more: [
      {
        en: 'It does not show that Claude finds more. Without our sentences it named most of the open holes in the replies that we read, and asked whether to repair them. Nobody answered.',
        'pt-br':
          'Isto não mostra que o Claude acha mais falhas. Sem as nossas frases, ele citou a maioria das falhas abertas nas respostas que lemos e perguntou se devia consertar. Ninguém respondeu.',
      },
      {
        en: 'Each job is 72% more expensive, which is proven, and takes longer.',
        'pt-br': 'Cada tarefa fica 72% mais cara, com prova, e demora mais.',
      },
    ],
  },
}

/** What a session knew in each test about remembering. */
const SAYS: Record<string, Words> = {
  'memory-said': {
    en: 'Only the person had said what is needed. This is the main question.',
    'pt-br': 'Só a pessoa tinha dito o que era preciso. É a pergunta principal.',
  },
  'memory-found': {
    en: 'Claude had already found the cause of a fault.',
    'pt-br': 'O Claude já tinha achado a causa de um defeito.',
  },
  'memory-changed': {
    en: 'Somebody had changed the project since then.',
    'pt-br': 'Alguém mudou o projeto depois disso.',
  },
  'memory-not-needed': {
    en: 'Nothing from before is needed: this only shows the price of having it.',
    'pt-br': 'Nada de antes é preciso: isto só mostra o preço de ter a memória instalada.',
  },
}

/** The counts of one test, on every side that was recorded. */
function rememberedOf({ row, entry, place }: Test, { tool, name }: ToolHead, suite: Suite): Remembered {
  const score = briefScoreOf(row.id, tool)
  return {
    ...place,
    says: SAYS[row.id] ?? place.name,
    task: score?.task && { items: score.task.items },
    tested: score?.tested,
    ways: rightWays(entry.standings).map((way) => {
      const role: Role = way.arm === tool ? 'tool' : way.arm === 'nothing' ? 'nothing' : 'simpler'
      return Object.assign({}, way, {
        role,
        name:
          role === 'tool'
            ? { en: name, 'pt-br': name }
            : role === 'nothing'
              ? NOTHING
              : labelOf(suite, entry, way.arm),
      })
    }),
  }
}

const ALLOWED = new Set(['proven', NAMED_LOSS, 'candidate'])

function factsOf(tests: Test[], sides: Side[], tool: string): Fact[] {
  const { of, only } = chosen(tool)
  return tests.flatMap(({ row }): Fact[] => {
    const { answer } = row
    if (!answer || row.unused || SOUGHT[row.id]) return []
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
        how: howOf(row.id),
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
  const plain = PLAIN[tool]
  const together = TOGETHER[tool]
  const jobs = tests
    .filter(({ row }) => row.section === 'jobs')
    .toSorted((a, b) => Number(a.row.id in SOUGHT) - Number(b.row.id in SOUGHT))
  const whole = plain ? byQuestion(jobs.map((test) => ({ ...test, id: test.row.id }))) : jobs
  const texts = tests.filter(({ row }) => row.section !== 'jobs')
  const leading = whole.length > 0 ? whole : texts.slice(0, 1)
  const sides = leading.flatMap((test) => sideOf(test, head, suite))
  const lines = texts.flatMap((test) => textOf(test, tool))
  return {
    suite: suiteId,
    tool,
    name: head.name,
    ...(plain && {
      plain: { ...plain, tests: whole.map((test) => rememberedOf(test, head, suite)) },
    }),
    ...(together && { together: { ...together, page: `${suite.repository}/blob/main/${together.page}` } }),
    answers: leading.map((test) =>
      saidOf(
        test,
        tool,
        sides.find(({ id }) => id === test.place.id),
      ),
    ),
    fives: leading.flatMap(({ place: { id, name } }) => {
      const five = fiveOfTest(id, tool)
      return five ? [{ id, name, five }] : []
    }),
    sides,
    jobs: whole.flatMap((test) => jobsOf(test, tool, sides)),
    texts: bestFirst(lines.filter(({ command }) => !command)),
    commands: bestFirst(lines.filter(({ command }) => command)),
    advice: adviceOf(factsOf(tests, sides, tool)),
  }
}
