import { KINDS } from '../../app/components/results/kinds.ts'
import { briefScoreOf } from '../../app/components/score/data.server.ts'
import { toolHead, type ToolHead } from '../../app/components/tool/data.server.ts'
import { evalOf } from '../data/evals.server.ts'
import type { Words } from '../data/status.ts'
import { suites, type Suite } from '../suites.ts'
import { testData } from './address.ts'
import { headOf } from './head.server.ts'
import { full, pagesOf } from './origin.ts'
import { absent } from './say.ts'
import { simplerWays } from './simpler.server.ts'
import { modelOf, summaryOf } from './summary.server.ts'
import { knownTest, mainNumbers, notMeasured, NO_PUBLIC_VERSION, usageOf, versionsOf } from './test.server.ts'
import { verdictOf, type Verdict } from './verdict.server.ts'

type Gap = { measure: string; name: Words; why: Words }

const NO_RELEASE = absent(
  'No test of this tool has a result yet, so no version was tested.',
  'Nenhum teste desta ferramenta tem resultado ainda, então nenhuma versão foi testada.',
)

const NO_NUMBERS = absent(
  'This test compares what two programs report, so it has no size or time.',
  'Este teste compara o que dois programas relatam, então não tem tamanho nem tempo.',
)

const NOT_JUDGED = absent(
  'This test judges the tool only against a simpler way. `summary` holds both sides, and the file of the test holds every number.',
  'Este teste só julga a ferramenta contra um jeito mais simples. `summary` tem os dois lados, e o arquivo do teste tem todos os números.',
)

const WHOLE_JOBS: Words = { en: 'Whole jobs with Claude', 'pt-br': 'Tarefas inteiras com o Claude' }

const suiteOf = (tool: string): Suite | undefined => suites.find((suite) => suite.tools[tool])

const planOf = ({ name }: ToolHead): Words => ({
  en: `Not tested yet. We will give Claude the same jobs with and without ${name}.`,
  'pt-br': `Ainda sem teste. Vamos dar ao Claude as mesmas tarefas com e sem ${name}.`,
})

/** One test of a tool, with its answer and its main numbers; its own file has every example. */
function testLine(tool: string, test: string) {
  const known = knownTest(tool, test)
  if (!known) return []
  const { entry, meta } = known
  const score = briefScoreOf(test, tool)
  const counted = entry.metrics.some(({ yesNo }) => !yesNo)
  return [
    {
      id: test,
      name: meta.name,
      answer: verdictOf(test, tool),
      version: versionsOf(entry),
      numbers: mainNumbers(known) ?? (counted ? NOT_JUDGED : NO_NUMBERS),
      summary: score ? summaryOf(score) : NO_NUMBERS,
      use_of_the_tool: usageOf(known),
      simpler_ways: simplerWays(known),
      pages: pagesOf(meta.page),
      data: full(testData(tool, test)),
    },
  ]
}

/** What no test of a tool has a number for, with the reason of its main test; an unused tool was not measured. */
function openOf({ tool, tests }: ToolHead): Gap[] {
  const [lead, ...others] = tests.filter(({ unused }) => !unused).map(({ id }) => notMeasured(id, tool))
  return (
    lead?.filter(({ measure }) => others.every((gaps) => gaps.some((gap) => gap.measure === measure))) ?? []
  )
}

/** Whole jobs first, then the measures that are missing. */
function gapsOf(head: ToolHead, suite: Suite): Gap[] {
  const withAi = head.tests.some(({ id }) => {
    const meta = evalOf(id, head.tool)
    return meta && modelOf(meta)
  })
  const waits = head.awaited || (suite.planned.includes(head.tool) && !withAi)
  const jobs = waits ? [{ measure: 'whole_jobs', name: WHOLE_JOBS, why: planOf(head) }] : []
  return jobs.concat(openOf(head))
}

/** The answer of a tool is the one of its main test, as on its page; a tool without a result says so. */
const answerOf = (head: ToolHead): Verdict & { test?: string } => {
  const [lead] = head.tests
  return lead
    ? Object.assign(verdictOf(lead.id, head.tool), { test: lead.id })
    : {
        id: 'no-result',
        word: { en: 'Not tested yet', 'pt-br': 'Ainda sem teste' },
        sentence: {
          en: `${planOf(head).en} That is no judgement of the tool.`,
          'pt-br': `${planOf(head)['pt-br']} Isso não é um julgamento da ferramenta.`,
        },
      }
}

const pageOf = (tool: string, suite: string): string => (tool === 'vxc' ? '/vxc' : `/${suite}/${tool}`)

/** What a list says about a tool: what it does, the version, the answer and where the rest is. */
export function toolLine(tool: string) {
  const suite = suiteOf(tool)
  const head = suite && toolHead(suite.id, tool)
  if (!suite || !head) return undefined
  const group = suite.categories.find(({ tools }) => tools.includes(tool))
  return {
    suite,
    head,
    line: {
      id: tool,
      name: head.name,
      does: head.what ?? { en: '', 'pt-br': '' },
      category: KINDS.find(({ id }) => id === group?.id)?.name ?? group?.name ?? SELF_CHECK,
      project: head.url ?? NO_PROJECT,
      version: {
        tested: head.versions[0] ?? (head.unreleased ? NO_PUBLIC_VERSION : NO_RELEASE),
        newest: head.newest ?? NO_NEWEST,
      },
      answer: answerOf(head),
      pages: pagesOf(pageOf(tool, suite.id)),
    },
  }
}

const SELF_CHECK: Words = { en: 'Check of the benchmark', 'pt-br': 'Conferência do benchmark' }
const NO_PROJECT = absent('The tool has no page of its own.', 'A ferramenta não tem página própria.')
const NO_NEWEST = absent(
  'The tests do not say which release was the newest one.',
  'Os testes não dizem qual era a versão mais nova.',
)

/** One tool with the answer and the main numbers of each of its tests. */
export function toolFile(tool: string) {
  const found = toolLine(tool)
  if (!found) return undefined
  const { suite, head, line } = found
  return Object.assign(headOf('tool'), line, {
    tests: head.tests.flatMap(({ id }) => testLine(tool, id)),
    not_measured: gapsOf(head, suite),
  })
}
