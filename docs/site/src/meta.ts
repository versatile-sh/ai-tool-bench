import { languageOf, languages, localize } from './languages.ts'
import { markdownPath, PUBLIC } from './machine/address.ts'

/** The name of the site in search results and shared links. */
export const SITE_NAME = 'Versatile Benchmark'
const PICTURE = `${PUBLIC}/share.png`

const whole = (path: string): string => new URL(path, PUBLIC).href.replace(/\/$/, '')

/** The title and description of a page, in the language of its address, with its one official address and the same page in the other languages; `part` is the page that an address only opens at one part. */
export function pageMeta(pathname: string, heading: string, description: string, part?: string) {
  const { locale } = languageOf(pathname)
  const title = heading.replace(/\.$/, '')
  const official = part ?? pathname
  return [
    { title: `${title} | ${SITE_NAME}` },
    { name: 'description', content: description },
    { property: 'og:title', content: title },
    { property: 'og:description', content: description },
    { property: 'og:type', content: 'website' },
    { property: 'og:site_name', content: SITE_NAME },
    { property: 'og:locale', content: locale },
    { property: 'og:url', content: whole(official) },
    { property: 'og:image', content: PICTURE },
    { property: 'og:image:width', content: '1200' },
    { property: 'og:image:height', content: '630' },
    { name: 'twitter:card', content: 'summary_large_image' },
    { tagName: 'link', rel: 'alternate', type: 'text/markdown', href: markdownPath(pathname) },
    { tagName: 'link', rel: 'canonical', href: whole(official) },
    ...languages.map(({ id, tag }) => ({
      tagName: 'link',
      rel: 'alternate',
      hrefLang: tag,
      href: whole(localize(id, official)),
    })),
    { tagName: 'link', rel: 'alternate', hrefLang: 'x-default', href: whole(localize('en', official)) },
  ]
}
