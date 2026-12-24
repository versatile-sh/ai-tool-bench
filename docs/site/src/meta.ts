import { languageOf } from './languages.ts'
import { markdownPath } from './machine/address.ts'

const SITE = 'bench.versatile.sh'

/** The title and description of a page, in the language of its address; `whole` is the page that an address only opens at one part. */
export function pageMeta(pathname: string, heading: string, description: string, whole?: string) {
  const { locale } = languageOf(pathname)
  const title = heading.replace(/\.$/, '')
  return [
    { title: `${title} | ${SITE}` },
    { name: 'description', content: description },
    { property: 'og:title', content: title },
    { property: 'og:description', content: description },
    { property: 'og:type', content: 'website' },
    { property: 'og:site_name', content: SITE },
    { property: 'og:locale', content: locale },
    { tagName: 'link', rel: 'alternate', type: 'text/markdown', href: markdownPath(pathname) },
    ...(whole ? [{ tagName: 'link', rel: 'canonical', href: whole }] : []),
  ]
}
