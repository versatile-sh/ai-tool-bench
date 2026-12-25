import { evalList } from '../data/evals.server.ts'
import { languageOf, localize, plainPath, type LanguageId } from '../languages.ts'
import { skillData, testData } from './address.ts'
import { full } from './origin.ts'
import { isAbsent } from './say.ts'
import { skillFile } from './skill-file.server.ts'
import { testFile } from './test.server.ts'
import { toolLine } from './tool.server.ts'

/** What the description of a set of results needs from the file that holds them. */
type Described = { name: string; description: string; measured: string[]; file: string; date?: string }

function ofTest(page: string, language: LanguageId): Described | undefined {
  const meta = evalList().find((entry) => entry.page === page)
  const file = meta && testFile(meta.tool, meta.id)
  if (!file) return undefined
  const [main] = file.results
  return {
    name: `${toolLine(meta.tool)?.line.name ?? meta.tool}: ${file.name[language]}`,
    description: `${file.question[language]} ${file.how[language]}`,
    measured: main?.measures.map(({ measure }) => measure) ?? [],
    file: testData(meta.tool, meta.id),
    ...(!isAbsent(file.date) && { date: file.date }),
  }
}

function ofSkill(page: string, language: LanguageId): Described | undefined {
  const [, name] = /^\/skills\/[\w-]+\/([\w-]+)$/.exec(page) ?? []
  const file = name === undefined ? undefined : skillFile(name)
  if (!file || file.pages.en !== full(page) || isAbsent(file.plan) || isAbsent(file.result)) return undefined
  const { does, plan, result } = file
  return {
    name: `Skill ${file.name}: ${does[language]}`,
    description: [plan.job, plan.judge].map((words) => words[language]).join(' '),
    measured: result.measures.map(({ id }) => id),
    file: skillData(file.name),
    ...(!isAbsent(result.date) && { date: result.date }),
  }
}

/** The results on a page as a data set, in the words that search engines and AIs share; nothing for a page without a test. */
export function datasetOf(page: string): string | undefined {
  const language = languageOf(page)
  const plain = plainPath(page)
  const found = ofTest(plain, language.id) ?? ofSkill(plain, language.id)
  if (!found) return undefined
  const address = full(page)
  const data = {
    '@context': 'https://schema.org',
    '@type': 'Dataset',
    '@id': `${address}#data`,
    name: found.name,
    description: found.description,
    url: address,
    inLanguage: language.tag,
    license: 'https://opensource.org/license/mit',
    isAccessibleForFree: true,
    creator: { '@type': 'Organization', name: 'Versatile', url: 'https://versatile.sh' },
    measurementTechnique: full(localize(language.id, '/how')),
    variableMeasured: found.measured,
    distribution: [
      { '@type': 'DataDownload', encodingFormat: 'application/json', contentUrl: full(found.file) },
    ],
    includedInDataCatalog: { '@type': 'DataCatalog', name: 'bench.versatile.sh', url: full('/') },
    ...(found.date && { dateCreated: found.date }),
  }
  return JSON.stringify(data).replaceAll('<', '\\u003c')
}
