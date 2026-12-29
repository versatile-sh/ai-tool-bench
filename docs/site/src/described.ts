import { PROGRAM, PROGRAM_PAGE } from './data/program.ts'
import { SOURCE } from './data/select.ts'
import type { Words } from './data/status.ts'
import { languageOf, localize } from './languages.ts'
import { PUBLIC } from './machine/address.ts'
import { SITE_NAME } from './meta.ts'

const ORGANIZATION = { '@type': 'Organization', name: 'Versatile', url: 'https://versatile.sh' }

const data = (value: object) => ({ 'script:ld+json': { '@context': 'https://schema.org', ...value } })

/** The site itself, for search engines and AIs that answer with a source. */
export const describedSite = (pathname: string) =>
  data({
    '@type': 'WebSite',
    name: SITE_NAME,
    alternateName: ['bench.versatile.sh', 'Versatile bench'],
    url: PUBLIC,
    inLanguage: languageOf(pathname).tag,
    publisher: ORGANIZATION,
  })

/** Our own program and the questions that its page answers. */
export function describedProgram(pathname: string, about: string, asked: { asks: Words; answer: Words }[]) {
  const { id, tag } = languageOf(pathname)
  const url = `${PUBLIC}${localize(id, PROGRAM_PAGE)}`
  return data({
    '@graph': [
      {
        '@type': 'SoftwareApplication',
        name: PROGRAM,
        description: about,
        url,
        inLanguage: tag,
        applicationCategory: 'DeveloperApplication',
        operatingSystem: 'Linux',
        isAccessibleForFree: true,
        sameAs: SOURCE.repository,
        publisher: ORGANIZATION,
      },
      {
        '@type': 'FAQPage',
        inLanguage: tag,
        mainEntity: asked.map(({ asks, answer }) => ({
          '@type': 'Question',
          name: asks[id],
          acceptedAnswer: { '@type': 'Answer', text: answer[id].replaceAll('`', '') },
        })),
      },
    ],
  })
}
