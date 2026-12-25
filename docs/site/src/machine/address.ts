import { PROGRAM_ID } from '../data/program.ts'
import { languages, plainPath } from '../languages.ts'
import { suites } from '../suites.ts'

/** Where this site is for everybody. */
export const PUBLIC = 'https://bench.versatile.sh'

/** The folder of the files for programs; the number changes when a field changes its meaning or goes away. */
export const DATA = '/data/v1'

/** The folder of the documents that say how every number is made. */
export const DOCS = '/docs'

export const toolData = (tool: string): string => `${DATA}/tools/${tool}.json`
export const testData = (tool: string, test: string): string => `${DATA}/tests/${tool}/${test}.json`
export const skillData = (skill: string): string => `${DATA}/skills/${skill}.json`

/** The file with the numbers behind a page about one tool, one test or one skill; nothing for every other page. */
export function dataOf(page: string): string | undefined {
  const [suite, tool = '', ...rest] = plainPath(page).split('/').slice(1)
  if (suite === 'vxc') return toolData('vxc')
  if (suite === 'skills') return rest[0] ? skillData(rest[0]) : undefined
  if (suite === 'best' || suite === PROGRAM_ID) return `${DATA}/best.json`
  const known = suites.find(({ id }) => id === suite)
  if (!known?.tools[tool]) return undefined
  const test = rest.find((part) => part in known.evals)
  return test ? testData(tool, test) : toolData(tool)
}

const homes = languages.map(({ prefix }) => prefix || '/')

/** The address of the same page as Markdown. */
export const markdownPath = (page: string): string => (page === '/' ? '/index.md' : `${page}.md`)

/** The page that an address of Markdown stands for; nothing when it is no such address. */
export function pageOfMarkdown(path: string): string | undefined {
  if (!path.endsWith('.md') || path.startsWith(`${DOCS}/`)) return undefined
  const page = path.slice(0, -'.md'.length)
  if (!page.endsWith('/index')) return page.length > 1 ? page : undefined
  const home = page.slice(0, -'/index'.length) || '/'
  return homes.some((known) => known === home) ? home : undefined
}

/** Links inside a page of Markdown lead to Markdown again; files, raw texts and other sites stay as they are. */
export function inMarkdown(href: string): string {
  const [, path = '', rest = ''] = href.match(/^(\/[^?#]*)?(.*)$/s) ?? []
  return !path || path.includes('.') || /\/(?:raw|lines)\//.test(path) ? href : `${markdownPath(path)}${rest}`
}

type Wish = { type: string; weight: number }

const wishesOf = (accept: string): Wish[] =>
  accept.split(',').map((part) => {
    const [type = '', ...settings] = part.split(';').map((piece) => piece.trim().toLowerCase())
    const weight = Number(settings.find((setting) => setting.startsWith('q='))?.slice(2) ?? 1)
    return { type, weight: Number.isNaN(weight) ? 0 : weight }
  })

/** Whether a reader asks for Markdown by name and wants it at least as much as a page. */
export function wantsMarkdown(accept: string | null): boolean {
  if (!accept?.includes('text/markdown')) return false
  const wishes = wishesOf(accept)
  const weightOf = (type: string): number => wishes.find((wish) => wish.type === type)?.weight ?? 0
  return weightOf('text/markdown') > 0 && weightOf('text/markdown') >= weightOf('text/html')
}
