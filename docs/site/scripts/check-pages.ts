import { existsSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { readCases } from '../src/data/store.server.ts'
import { DATA } from '../src/machine/address.ts'
import { bareColoursIn } from '../src/machine/bare-colours.ts'
import { nameFinder } from '../src/machine/names.ts'
import { full } from '../src/machine/origin.ts'
import { createHandler } from '../src/main.ts'
import { dataRoot } from '../src/root.ts'
import { explains, oldLabelIn } from '../src/old-labels.ts'
import { suites } from '../src/suites.ts'

/** Follows every link of every page. Without a base address it asks the built server in this process. */
const base = process.argv[2]
const origin = base ?? 'http://bench.test'
const handle = base ? undefined : await createHandler()
const ask = (url: URL): Promise<Response> =>
  handle ? handle(new Request(url)) : fetch(url, { redirect: 'manual' })

/** Names that no page may hold stand in a file outside this repository. Without that file nothing else changes. */
const list = process.env['BENCH_NAMES']
const nameOn = list ? nameFinder(readFileSync(list, 'utf8')) : undefined

/** A tool that only waits for its test is reached from the start as well, so its page has to answer. */
const waiting = suites.flatMap((suite) => Object.keys(suite.awaited).map((tool) => `/${suite.id}/${tool}`))

/** The addresses that a program asks for without a link. */
const known = [
  '/robots.txt',
  '/sitemap.xml',
  '/llms.txt',
  '/llms-full.txt',
  '/pt-br/llms.txt',
  '/pt-br/llms-full.txt',
  `${DATA}/index.json`,
]
/** The addresses of the sitemap. Each has to be a page of its own and not the way to another one. */
const mapped = new Set<string>()

const failures: string[] = []
const from = new Map<string, string>(
  ['/', ...waiting]
    .flatMap((path): [string, string][] => [
      [path, 'the start'],
      [path === '/' ? '/pt-br' : `/pt-br${path}`, 'the start'],
    ])
    .concat(known.map((path) => [path, 'the start'])),
)
const ids = new Map<string, Set<string>>()
const anchors = new Map<string, string>()

/** A folder has no lines, so a link may name it and none of its lines. */
const linesOf = (file: string): number =>
  statSync(file).isDirectory() ? 0 : readFileSync(file, 'utf8').split('\n').length

const repositoryFile = (url: URL, page: string): void => {
  const suite = suites.find((entry) => url.href.startsWith(`${entry.repository}/blob/`))
  if (!suite) return
  const path = url.href
    .slice(`${suite.repository}/blob/`.length)
    .split('#')[0]
    ?.replace(/^[^/]+\//, '')
  const file = join(dataRoot(), path ?? '')
  if (!existsSync(file)) failures.push(`${path} is not a file of the repository (linked from ${page})`)
  else if (Number(url.hash.match(/^#L(\d+)$/)?.[1] ?? 0) > linesOf(file))
    failures.push(`${path}${url.hash} is past the end of the file (linked from ${page})`)
}

/** Files for programs give whole addresses of the public site; here they lead to the site that is checked. */
const here = (href: string): string =>
  href.startsWith(full('/')) ? href.slice(full('/').length) || '/' : href

function follow(href: string, page: string): void {
  const url = new URL(here(href.replaceAll('&amp;', '&')), new URL(page, origin))
  if (url.origin !== new URL(origin).origin) {
    repositoryFile(url, page)
    return
  }
  const target = `${url.pathname}${url.search}`
  if (url.hash) anchors.set(`${target}${url.hash}`, page)
  if (!from.has(target)) from.set(target, page)
}

/** Text of a tool or a project is quoted as data; every other text is ours. */
const isQuoted = (page: string): boolean => /\/raw\/|\/pair\/|\/lines\//.test(page)

/** The links in Markdown, in the map for AIs and in the files with the numbers. */
function followText(text: string, type: string, page: string): void {
  if (type.startsWith('application/json')) {
    for (const [, href] of text.matchAll(/"(https?:\/\/[^"{}]+)"/g)) if (href) follow(href, page)
    return
  }
  if (type.startsWith('application/xml')) {
    for (const [, href = ''] of text.matchAll(/<loc>([^<]+)<\/loc>/g)) {
      mapped.add(here(href))
      follow(href, page)
    }
    return
  }
  const prose = text.replace(/^(`{3,}).*?^\1$/gms, '').replace(/(?<!`)(`+)(?!`).*?(?<!`)\1(?!`)/g, '')
  for (const [, href] of prose.matchAll(/\]\(([^()\s]+)\)/g))
    if (href && !/^(mailto|data):/.test(href)) follow(href, page)
}

/** What a page says in its own words: a quoted request or answer, code and the data of a script are not ours. */
const readable = (html: string): string =>
  html.replaceAll(/<(script|style|pre|code|q|blockquote)\b[^]*?<\/\1>/g, ' ').replaceAll(/<[^>]*>/g, ' ')

/** A busy computer can need more time for a page than the server gives it, so a page that fails is asked again. */
async function answerOf(page: string): Promise<Response> {
  const first = await ask(new URL(page, origin))
  return first.status === 500 ? ask(new URL(page, origin)) : first
}

async function visit(page: string): Promise<void> {
  const response = await answerOf(page)
  const location = response.headers.get('location')
  if (mapped.has(page) && location) failures.push(`${page} is in the sitemap and leads to ${location}`)
  if (response.status >= 300 && response.status < 400 && location) follow(location, page)
  else if (response.status !== 200)
    failures.push(`${page} answers ${response.status} (linked from ${from.get(page)})`)
  const type = response.headers.get('content-type') ?? ''
  if (isQuoted(page) || !/^(?:text\/(?:html|markdown|plain)|application\/(?:json|xml))/.test(type)) return
  const html = await response.text()
  const line = nameOn?.(html)
  if (line !== undefined) failures.push(`${page} holds the name in line ${line} of the file in BENCH_NAMES`)
  if (!type.startsWith('text/html')) {
    followText(html, type, page)
    return
  }
  const label = explains(page) ? undefined : oldLabelIn(readable(html))
  if (label) failures.push(`${page} says “${label}” and not what the test found`)
  for (const { tone, number, row } of await bareColoursIn(html))
    failures.push(`${page} shows “${number}” as ${tone} without the reason: ${row.slice(0, 120)}`)
  ids.set(page, new Set([...html.matchAll(/\sid="([^"]+)"/g)].flatMap((match) => match[1] ?? [])))
  for (const [, href] of html.matchAll(/<(?:a|link|script|img|source)\b[^>]*?\s(?:href|src)="([^"]+)"/g))
    if (href && !/^(mailto|data):/.test(href)) follow(href, page)
}

/** A server draws one page after the other, and the time that a page may take runs while it waits. */
const AT_ONCE = handle ? 1 : 4

/** One round per step away from the start, a few addresses of another server at a time. */
async function crawl(seen = 0): Promise<void> {
  const next = [...from.keys()].slice(seen, seen + AT_ONCE)
  if (next.length === 0) return
  await Promise.all(next.map(visit))
  return crawl(seen + next.length)
}

await crawl()

for (const [link, page] of anchors) {
  const [target = '', hash = ''] = link.split('#')
  if (ids.has(target) && !ids.get(target)?.has(decodeURIComponent(hash)))
    failures.push(`${link} has no such place on the page (linked from ${page})`)
}

const linked = [...from.keys(), ...anchors.keys()].join('\n')
let cases = 0
for (const suite of suites)
  for (const { id } of readCases(suite)) {
    cases++
    if (!new RegExp(`[/#]${id}([/#?\\n]|$)`).test(linked))
      failures.push(`${suite.results}/${id}.json has no page: nothing links to ${id}`)
  }

for (const failure of failures) console.error(failure)
console.log(`${from.size} addresses, ${cases} results of ours, ${failures.length} broken`)
process.exit(failures.length > 0 ? 1 : 0)
