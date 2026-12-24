import { evalList } from '../data/evals.server.ts'
import { languageOf, localize, plainPath } from '../languages.ts'
import { testData } from './address.ts'
import { full } from './origin.ts'
import { isAbsent } from './say.ts'
import { testFile } from './test.server.ts'
import { toolLine } from './tool.server.ts'

/** The results of a test as a data set, in the words that search engines and AIs share; nothing for a page without a test. */
export function datasetOf(page: string): string | undefined {
  const language = languageOf(page)
  const plain = plainPath(page)
  const meta = evalList().find((entry) => entry.page === plain)
  const file = meta && testFile(meta.tool, meta.id)
  if (!file) return undefined
  const address = full(page)
  const [main] = file.results
  const data = Object.assign(
    {
      '@context': 'https://schema.org',
      '@type': 'Dataset',
      '@id': `${address}#data`,
      name: `${toolLine(meta.tool)?.line.name ?? meta.tool}: ${file.name[language.id]}`,
      description: `${file.question[language.id]} ${file.how[language.id]}`,
      url: address,
      inLanguage: language.tag,
      license: 'https://opensource.org/license/mit',
      isAccessibleForFree: true,
      creator: { '@type': 'Organization', name: 'Versatile', url: 'https://versatile.sh' },
      measurementTechnique: full(localize(language.id, '/how')),
      variableMeasured: main?.measures.map(({ measure }) => measure) ?? [],
      distribution: [
        {
          '@type': 'DataDownload',
          encodingFormat: 'application/json',
          contentUrl: full(testData(meta.tool, meta.id)),
        },
      ],
      includedInDataCatalog: { '@type': 'DataCatalog', name: 'bench.versatile.sh', url: full('/') },
    },
    !isAbsent(file.date) && { dateCreated: file.date },
  )
  return JSON.stringify(data).replaceAll('<', '\\u003c')
}
