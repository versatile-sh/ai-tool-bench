import { choiceTable } from '../data/choices.server.ts'
import { evalList } from '../data/evals.server.ts'
import type { Words } from '../data/status.ts'
import { suites } from '../suites.ts'
import { DATA, skillData, testData, toolData } from './address.ts'
import { headOf } from './head.server.ts'
import { MEANINGS } from './meanings.ts'
import { full, pagesOf } from './origin.ts'
import { simplerWays } from './simpler.server.ts'
import { skillLines } from './skill-file.server.ts'
import { knownTest } from './test.server.ts'
import { toolLine } from './tool.server.ts'
import { verdictOf } from './verdict.server.ts'

export const ABOUT: Words = {
  en: 'The same jobs without and with each AI tool, measured by us: does the work still get done, what does it cost and how long does it take? Each tool is compared only with the same work without it. No number of anybody else is used.',
  'pt-br':
    'As mesmas tarefas sem e com cada ferramenta de IA, medidas por nós: o trabalho continua certo, quanto custa e quanto demora? Cada ferramenta só é comparada com o mesmo trabalho sem ela. Nenhum número de outras pessoas é usado.',
}

/** Every tool with a page, the measured ones first; without a result a tool has one only while it waits for a test. */
export const toolNames = (): string[] => {
  const measured = new Set(evalList().map(({ tool }) => tool))
  const all = suites.flatMap(({ awaited, categories }) =>
    categories.flatMap(({ tools }) => tools.filter((tool) => measured.has(tool) || tool in awaited)),
  )
  return all.filter((tool) => measured.has(tool)).concat(all.filter((tool) => !measured.has(tool)))
}

/** Every test with a result, in the order of the site. */
export const testLines = () =>
  evalList().flatMap(({ id, tool, name, page, items }) => {
    const known = knownTest(tool, id)
    if (!known) return []
    return [
      {
        id,
        tool,
        name,
        examples_count: items,
        answer: verdictOf(id, tool),
        simpler_ways: simplerWays(known),
        pages: pagesOf(page),
        data: full(testData(tool, id)),
      },
    ]
  })

/** What there is: every tool, every test and every skill, with the answer of each and the address of its file. */
export function indexFile() {
  return Object.assign(headOf('index'), {
    about: ABOUT,
    addresses: Object.assign(
      {
        llms: full('/llms.txt'),
        llms_full: full('/llms-full.txt'),
        tool: full(toolData('{tool}')),
        test: full(testData('{tool}', '{test}')),
        skill: full(skillData('{skill}')),
        schema: full(`${DATA}/schema.json`),
      },
      choiceTable() && { best: full(`${DATA}/best.json`) },
    ),
    meanings: MEANINGS,
    tools: toolNames().flatMap((tool) => {
      const found = toolLine(tool)
      return found
        ? [
            Object.assign(found.line, {
              tests: found.head.tests.map(({ id }) => id),
              data: full(toolData(tool)),
            }),
          ]
        : []
    }),
    tests: testLines(),
    skills: skillLines(),
  })
}
