import { TABS as METHOD } from '../../app/components/how/tabs.ts'
import { people } from '../../app/components/people/data.server.ts'
import { TABS } from '../../app/components/results/kinds.ts'
import { races } from '../../app/components/vxc/data.server.ts'
import { choiceTable } from '../data/choices.server.ts'
import { evalList } from '../data/evals.server.ts'
import { PROGRAM_PAGE } from '../data/program.ts'
import { languages, localize } from '../languages.ts'
import { suites } from '../suites.ts'
import { toolNames } from './index.server.ts'
import { full } from './origin.ts'

/** A tool of our own has pages of its own beside the list. */
const listed = (tool: string): boolean => !suites.some(({ own }) => own.includes(tool))

const pageOf = (tool: string): string =>
  `/${suites.find(({ tools, awaited }) => tool in tools || tool in awaited)?.id ?? 'ai'}/${tool}`

/** Every page with something of its own, by its address without a language. An example is reached from the page of its test. */
export function pages(): string[] {
  const [, ...tabs] = METHOD
  const [, ...tasks] = races()
  return [
    '/',
    ...(choiceTable() ? ['/best', PROGRAM_PAGE] : []),
    ...TABS.map(({ path }) => path),
    ...toolNames().filter(listed).map(pageOf),
    ...evalList().flatMap(({ tool, page }) => (listed(tool) ? [page] : [])),
    '/skills',
    ...people().flatMap(({ id, skills }) => skills.map(({ name }) => `/skills/${id}/${name}`)),
    ...(races().length > 0 ? ['/vxc'] : []),
    ...tasks.map(({ id }) => `/vxc/${id}`),
    '/how',
    ...tabs.map((tab) => `/how/${tab}`),
  ]
}

const escaped = (text: string): string => encodeURI(text).replaceAll('&', '&amp;').replaceAll("'", '&apos;')

/** Every page in every language for programs that collect pages, each beside the same page in the other language. */
export function sitemap(): string {
  const entries = pages().flatMap((page) => {
    const others = languages
      .map(({ id, tag }) => {
        const address = escaped(full(localize(id, page)))
        return `<xhtml:link rel="alternate" hreflang="${tag}" href="${address}"/>`
      })
      .join('')
    return languages.map(({ id }) => `<url><loc>${escaped(full(localize(id, page)))}</loc>${others}</url>`)
  })
  return [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">',
    ...entries,
    '</urlset>',
    '',
  ].join('\n')
}

/** The names that programs of AI companies give themselves when they read a site. */
const AI_READERS = [
  'GPTBot',
  'OAI-SearchBot',
  'ChatGPT-User',
  'ClaudeBot',
  'Claude-User',
  'Claude-SearchBot',
  'PerplexityBot',
  'Perplexity-User',
  'Google-Extended',
  'Applebot-Extended',
  'Amazonbot',
  'DuckAssistBot',
  'MistralAI-User',
  'meta-externalagent',
  'CCBot',
]

/** Everybody may read everything; the readers of AI companies are named, so that nobody has to guess. */
export const robots = (): string =>
  [
    '# Everybody may read every page and every file here, programs and AIs too.',
    `# A short map for AIs: ${full('/llms.txt')}`,
    '',
    'User-agent: *',
    'Allow: /',
    '',
    ...AI_READERS.map((name) => `User-agent: ${name}`),
    'Allow: /',
    '',
    `Sitemap: ${full('/sitemap.xml')}`,
    '',
  ].join('\n')
