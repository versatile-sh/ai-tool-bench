import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { people } from '../../app/components/people/data.server.ts'
import { NO_FAIR_TEST } from '../../app/components/people/untested.ts'
import { NAMES, share, valueOf } from '../../app/components/score/words.ts'
import { select } from '../../app/components/select/data.server.ts'
import { DOES, lineWords, whereSaid } from '../../app/components/select/words.ts'
import { timesOf } from '../../app/components/vxc/bars.tsx'
import { findings, races } from '../../app/components/vxc/data.server.ts'
import { builtOf } from '../../app/components/vxc/kinds.ts'
import { evalList, type Eval } from '../data/evals.server.ts'
import { IDLE } from '../data/notes.ts'
import { labelled, typed } from '../data/proofs.ts'
import { report } from '../data/report.server.ts'
import { REPOSITORY } from '../data/select.ts'
import { caseOf } from '../data/store.server.ts'
import { int, percent } from '../format.ts'
import type { LanguageId } from '../languages.ts'
import { suiteById, suites } from '../suites.ts'
import { fileAt } from './files.server.ts'
import { toolNames } from './index.server.ts'
import { full } from './origin.ts'
import { skillTest } from './skill.server.ts'
import { modelOf } from './summary.server.ts'

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const MAP = '/llms.txt'
const ALL = '/llms-full.txt'

/** Facts that an answer rests on, by the address where they stand. */
type Rests = Record<string, () => string[]>

const written = new Map<string, string>()

/** The text at an address, written once for all questions. */
function text(path: string): string {
  const known = written.get(path) ?? fileAt(path)?.body ?? ''
  written.set(path, known)
  return known
}

const sum = (values: (number | undefined)[]): number =>
  values.reduce((total: number, value) => total + (value ?? 0), 0)

/** The tests that say something about a tool: the ones in which an AI worked with it, or the ones of texts. */
const testsOf = (tool: string, kind: 'ai' | 'texts'): Eval[] =>
  evalList().filter(
    (meta) => meta.tool === tool && (kind === 'ai') === Boolean(modelOf(meta)) && !report(meta).use?.unused,
  )

/** One test as the benchmark wrote it, with the side without the tool and the one that speaks for it. */
function raw(meta: Eval) {
  const suite = suiteById(meta.suite)
  const entry = suite && caseOf(suite, meta.id, meta.tool)
  const { base, main } = report(meta)
  return {
    items: entry?.items ?? [],
    base: base.arm,
    main: main.arm,
    pair: entry?.comparisons.find(({ arm, against }) => arm === main.arm && against === base.arm),
    meanOf: (arm: string, metric: string): number | undefined =>
      entry?.standings.find((one) => one.arm === arm)?.scores[metric]?.mean,
  }
}

/** What the tests of texts say of a tool and of each simpler way: how much less to read, and the facts kept. */
function told(tool: string): Rests {
  const each = testsOf(tool, 'texts').map((meta) => {
    const { items, base, main } = raw(meta)
    const tokens = (arm: string): number => sum(items.map(({ metrics }) => metrics['tokens']?.[arm]))
    const wanted = int('en', sum(items.map(({ facts }) => facts?.wanted)))
    const kept = (arm: string): string =>
      `${int('en', sum(items.map(({ facts }) => facts?.arms[arm])))} of ${wanted}`
    const size = (arm: string): string => {
      const change = 100 * (tokens(arm) / tokens(base) - 1)
      return `${share('en', change)} ${change < 0 ? 'less' : 'more'} to read`
    }
    const simple = meta.sides.filter(({ arm, role }) => role === 'control' && !IDLE.test(arm))
    return {
      map: [size(main)].concat(simple.flatMap(({ arm }) => [size(arm), `, ${kept(arm)} `])),
      all: `Facts kept: ${kept(main)}`,
    }
  })
  return { [MAP]: () => each.flatMap(({ map }) => map), [ALL]: () => each.map(({ all }) => all) }
}

/** The rows of the commands that start with `command`, as the tables of the long text have them. */
const rowsOf = (tool: string, command: string): string[] =>
  testsOf(tool, 'texts').flatMap((meta) => {
    const { items, base, main } = raw(meta)
    const { rows } = labelled(items.map(({ commands }) => commands[base]))
    return items.flatMap(({ commands, metrics }, index) => {
      const [without, own] = [metrics['tokens']?.[base], metrics['tokens']?.[main]]
      const name = rows[index]?.job.replace(/\s+/g, ' ').replaceAll('|', '\\|')
      if (!typed(commands[base] ?? '').command.startsWith(command) || !without || own === undefined) return []
      const change = percent('en', 100 * (own / without - 1))
      return [`| ${name} | ${int('en', without)} | ${int('en', own)} | ${change} |`]
    })
  })

/** How the map says that nobody knows yet what an AI does with some of the tools. */
function unknown(): string[] {
  const planned = suites.flatMap((suite) =>
    suite.planned.map((tool) => ({
      name: suite.tools[tool]?.name ?? tool,
      known: testsOf(tool, 'ai').length > 0,
    })),
  )
  const waiting = planned.filter(({ known }) => !known).map(({ name }) => name)
  const asked = 'whether an AI works faster, cheaper or more often right'
  if (waiting.length === planned.length) return [`Not known yet: ${asked} with a tool.`]
  return waiting.length > 0 ? [`Not known yet for ${waiting.join(', ')}: ${asked} with them.`] : []
}

/** One measure of the jobs that an AI did with a tool, one job on average, or that nobody knows it yet. */
function average(tool: string, id: 'wait' | 'price', metric: string): string[] {
  const means = testsOf(tool, 'ai').flatMap((meta) => {
    const { base, main, pair, meanOf } = raw(meta)
    const both = pair?.metrics[metric]
    const [without, own] = both
      ? [both.referenceTotal, both.candidateTotal].map((total) => (total ?? 0) / both.n)
      : [meanOf(base, metric), meanOf(main, metric)]
    if (without === undefined || own === undefined) return []
    const said = [without, own].map((value) => valueOf('en', id, { value }))
    return [`${NAMES[id].en}: ${said[0]} without, ${said[1]} with`]
  })
  return means.length > 0 ? means : unknown()
}

/** How many of all tries came out right on both sides, where a test compares a tool with an AI alone. */
const rightAnswers = (): string[] =>
  evalList()
    .filter((meta) => modelOf(meta) && !report(meta).use?.unused)
    .flatMap((meta) => {
      const [check] = raw(meta).pair?.outcomes ?? []
      if (!check) return []
      const [without, own] = [check.reference, check.candidate].map(
        ({ passed, total }) => `${int('en', passed)} of ${int('en', total)}`,
      )
      return [`${without} without, ${own} with`]
    })

/** What our own tool does, whether one can have it, and how many of its calls are on today. */
function ownTool(): string[] {
  const { on = 0 } = select()?.counts ?? {}
  return [DOES.en, whereSaid('en', REPOSITORY), `- ${lineWords('en', 'on', on).what}`]
}

const nameOf = (tool: string): string => suites.map(({ tools }) => tools[tool]?.name).find(Boolean) ?? tool

/** What the map says about a skill: its answer, or its name among the skills of its author that wait for a test. */
function ofSkill(name: string, language: LanguageId): string[] {
  const none = language === 'en' ? 'no result yet' : 'ainda sem resultado'
  const own = people().find(({ skills }) => skills.some((skill) => skill.name === name))?.skills ?? []
  const found = own.length > 0 ? skillTest({ name }) : undefined
  if (found) return [`  - [${name}](`, found.answer.word[language], found.answer.sentence[language]]
  const waiting = own.filter((skill) => !skillTest(skill) && !NO_FAIR_TEST[skill.id])
  return [none, waiting.map((skill) => skill.name).join(', ')]
}

/** What people ask their AI, and what a right answer rests on, worked out from the raw results. */
const QUESTIONS: { asks: string; about?: string; rests: Rests }[] = [
  {
    asks: 'Which tool should I use to make git log shorter for my coding agent?',
    about: 'rtk',
    rests: { [ALL]: () => rowsOf('rtk', 'git log') },
  },
  {
    asks: 'Is esbuild worth it to shrink JavaScript files before my AI reads them?',
    about: 'esbuild',
    rests: told('esbuild'),
  },
  {
    asks: 'Does rtk slow my agent down?',
    about: 'rtk',
    rests: { [MAP]: () => average('rtk', 'wait', 'time waiting for the model in ms') },
  },
  {
    asks: 'What is the best way to give a web page to an AI?',
    about: 'html-to-markdown',
    rests: told('html-to-markdown'),
  },
  {
    asks: 'Does caveman really save money?',
    about: 'caveman',
    rests: { [MAP]: () => average('caveman', 'price', 'cost in dollars') },
  },
  {
    asks: 'TOON or plain JSON: which one should I send to Claude to pay less?',
    about: 'toon',
    rests: told('toon'),
  },
  {
    asks: 'Should I let my agent use difftastic instead of git diff?',
    about: 'difftastic',
    rests: told('difftastic'),
  },
  {
    asks: 'Is vxc really faster than golangci-lint, and does it find the same problems?',
    about: 'vxc',
    rests: {
      [MAP]: () => {
        const { equal, all } = builtOf(findings()?.rows ?? [])
        const same = all > 0 ? [`report the same in ${equal} of ${all} repositories that build`] : []
        return races()
          .map(({ time }) => `vxc is ${timesOf('en', time.values)} as fast as golangci-lint`)
          .concat(same)
      },
    },
  },
  {
    asks: 'Which of these tools makes the AI give better answers?',
    rests: { [MAP]: () => unknown().concat(rightAnswers()) },
  },
  {
    asks: 'My agent keeps reading huge code files. Which tool helps with that, and what do I lose?',
    about: 'ast-grep',
    rests: told('ast-grep'),
  },
  {
    asks: 'A skill tdd do Matt Pocock melhora mesmo o código que a IA escreve?',
    rests: { '/pt-br/llms.txt': () => ofSkill('tdd', 'pt-br') },
  },
  {
    asks: 'Is the skill unslop worth it, or is one plain sentence enough to get the AI tone out of a text?',
    rests: { [MAP]: () => ofSkill('unslop', 'en') },
  },
  ...(select()
    ? [
        {
          asks: 'Is there one program that picks the right one of these tools for each command by itself?',
          rests: { [MAP]: ownTool },
        },
      ]
    : []),
  {
    asks: 'Which of these AI tools are the best ones, for what, and why?',
    rests: { [MAP]: () => toolNames().map((tool) => `- [${nameOf(tool)}`) },
  },
]

/** A question about a tool has an answer here only while the site names the tool. */
const answered = QUESTIONS.filter(({ about }) => about === undefined || toolNames().includes(about))

describe('what people ask their AI about the tools', () => {
  test.each(answered)('$asks', ({ about, rests }) => {
    const found = Object.entries(rests).flatMap(([address, facts]) =>
      facts().map((fact) => ({ address, fact })),
    )
    if (about) found.push({ address: MAP, fact: `- [${nameOf(about)}` })
    expect(found.length).toBeGreaterThan(0)
    for (const { address, fact } of found) expect(text(address)).toContain(fact)
  })

  test('is answered at addresses that the map names', () => {
    const addresses = new Set(QUESTIONS.flatMap(({ rests }) => Object.keys(rests)))
    for (const address of addresses) if (!address.endsWith(MAP)) expect(text(MAP)).toContain(full(address))
  })

  test('has an answer or the words that nobody measured it for every tool', () => {
    const lines = text(MAP).split('\n')
    for (const tool of toolNames()) {
      const line = lines.find((one) => one.startsWith(`- [${nameOf(tool)}`)) ?? ''
      expect(line).not.toBe('')
      if (!line.includes('/data/v1/tools/')) expect(line).toEndWith('No result yet.')
    }
  })
})
