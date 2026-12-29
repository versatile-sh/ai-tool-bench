import { join, normalize } from 'node:path'
import { createRequestHandler, type ServerBuild } from 'react-router'
import type { Encoding } from './compress.ts'
import { csp, EDGE_CACHE, edgeForever, immutableCache, revalidateCache, securityHeaders } from './headers.ts'
import { dataOf, inMarkdown, markdownPath, pageOfMarkdown, wantsMarkdown } from './machine/address.ts'
import { toMarkdown } from './machine/markdown.ts'
import { full as wholeAddress } from './machine/origin.ts'
import { atInstallHost } from './install-host.ts'
import { dayOf } from './next.ts'
import { pageCache, type Stored } from './page-cache.ts'

/** What the built pages know of the one store of data in this process. */
type Store = { dataVersion: () => string; datasetOf: (page: string) => string | undefined }
type Built = ServerBuild & { entry: { module: Store } }

const holds = <Name extends string>(value: unknown, name: Name): value is Record<Name, unknown> =>
  typeof value === 'object' && value !== null && name in value

const isBuild = (value: unknown): value is Built =>
  holds(value, 'routes') &&
  holds(value, 'entry') &&
  holds(value.entry, 'module') &&
  holds(value.entry.module, 'dataVersion') &&
  holds(value.entry.module, 'datasetOf')

async function loadBuild(): Promise<Built> {
  const module: unknown = await import(serverBuild)
  if (!isBuild(module)) throw new Error(`${serverBuild} is not a server build. Run the build first.`)
  return module
}

const clientRoot = join(import.meta.dir, '../build/client')
const serverBuild = join(import.meta.dir, '../build/server/index.js')
/** Stands for this server in the requests that it asks itself. */
const LOCAL = 'http://localhost'
/** How long requests in flight may take to finish once the process is asked to stop. */
const DRAIN_MS = 3000
const compressible = /^(text\/|application\/(json|xml|manifest\+json|javascript)|image\/svg\+xml)/

const FILTERS = ['tool', 'evidence', 'verdict', 'by', 'view', 'how', 'kind', 'sort', 'text', 'side', 'way']
/** How often one part may stand in the query, such as a text for each one that is open. */
const MOST = 16
/** The words of a second table on one page: its order and its side carry the name of its test. */
const SECOND = /^sort-[\w-]{1,60}$/
const SECONDS = 4

/** The only part of the query a page depends on, in one order, so that it can be part of the cache key. */
export function filters(query: URLSearchParams): string {
  const seconds = [...new Set(query.keys())].filter((name) => SECOND.test(name))
  const kept = [...FILTERS, ...seconds.toSorted().slice(0, SECONDS)].flatMap((name) =>
    query
      .getAll(name)
      .slice(0, MOST)
      .filter((value) => /^[\w-]{1,40}$/.test(value))
      .map((value) => `${name}=${value}`),
  )
  return kept.length > 0 ? `?${kept.join('&')}` : ''
}

function negotiate(accept: string | null): Encoding | null {
  if (!accept) return null
  if (/\bbr\b/.test(accept)) return 'br'
  if (/\bgzip\b/.test(accept)) return 'gzip'
  return null
}

/** A rendered page as Markdown, with its names, its address and the file with its numbers above it. */
function written(html: string, page: string): Uint8Array<ArrayBuffer> {
  const data = dataOf(page)
  const text = toMarkdown(html, ({ title, about, language }) => [
    ['title', title],
    ['about', about],
    ['language', language],
    ['page', wholeAddress(page)],
    ['data', data && wholeAddress(data)],
    ['all pages', wholeAddress('/llms.txt')],
  ])
  return new TextEncoder().encode(text)
}

/** A page with its data set described in the head, for search engines and AIs. */
const described = (html: string, dataset: string): string =>
  html.replace('</head>', () => `<script type="application/ld+json">${dataset}</script></head>`)

const isPage = (type: string | undefined): boolean => type?.startsWith('text/html') ?? false

/** The headers of one page in one of its two forms, each naming the other one. */
const headersOf = (page: string, markdown: boolean, html: string): Record<string, string> =>
  markdown
    ? { 'content-type': 'text/markdown; charset=utf-8', link: `<${wholeAddress(page)}>; rel="canonical"` }
    : {
        'content-security-policy': csp(html),
        link: `<${markdownPath(page)}>; rel="alternate"; type="text/markdown"`,
      }

async function send(
  cache: ReturnType<typeof pageCache>,
  request: Request,
  stored: Stored,
  hit: boolean,
): Promise<Response> {
  const headers: Record<string, string> = {
    ...stored.headers,
    etag: stored.etag,
    'x-cache': hit ? 'hit' : 'miss',
    vary: stored.headers['link'] ? 'accept, accept-encoding' : 'accept-encoding',
  }
  if (request.headers.get('if-none-match') === stored.etag)
    return new Response(null, { status: 304, headers })
  const type = stored.headers['content-type'] ?? ''
  const encoding = compressible.test(type) ? negotiate(request.headers.get('accept-encoding')) : null
  if (!encoding)
    return new Response(request.method === 'HEAD' ? null : stored.body, { status: stored.status, headers })
  const body = await cache.encoded(stored, encoding)
  return new Response(request.method === 'HEAD' ? null : body, {
    status: stored.status,
    headers: { ...headers, 'content-encoding': encoding },
  })
}

/** The same address without the slashes at its end. Only the path changes, so it can never lead to another site. */
export function withoutLastSlash(url: URL, path: string): string {
  const there = new URL(url)
  there.pathname = path.replace(/\/+$/, '')
  return there.href
}

/** Builds the request handler: built files from disk, every page rendered from the data folder and kept until the data or the day changes. */
export async function createHandler(): Promise<(request: Request) => Promise<Response>> {
  const build = await loadBuild()
  const { dataVersion, datasetOf } = build.entry.module
  const render = createRequestHandler(build, 'production')
  const cache = pageCache()

  async function file(request: Request, path: string): Promise<Response | null> {
    const full = normalize(join(clientRoot, path))
    if (!full.startsWith(`${clientRoot}/`)) return null
    const source = Bun.file(full)
    if (!(await source.exists())) return null
    const key = `file:${full}:${source.lastModified}`
    const stored =
      cache.get(key) ??
      cache.put(
        key,
        200,
        {
          ...securityHeaders,
          'content-type': source.type,
          'cache-control': path.startsWith('/assets/') ? immutableCache : revalidateCache,
          [EDGE_CACHE]: edgeForever,
        },
        await source.bytes(),
      )
    return send(cache, request, stored, true)
  }

  return async (request) => {
    const url = new URL(request.url)
    let path: string
    try {
      path = decodeURIComponent(url.pathname)
    } catch {
      return new Response('Bad request', { status: 400, headers: securityHeaders })
    }
    if (path === '/up')
      return new Response('ok', { headers: { 'content-type': 'text/plain', 'cache-control': 'no-store' } })
    const elsewhere = atInstallHost(request, url.hostname)
    if (elsewhere) return elsewhere
    if (request.method !== 'GET' && request.method !== 'HEAD')
      return new Response('Method not allowed', { status: 405, headers: securityHeaders })
    if (path.length > 1 && path.endsWith('/')) return Response.redirect(withoutLastSlash(url, path), 301)
    if (path.includes('.') && !path.endsWith('.data')) {
      const found = await file(request, path)
      if (found) return found
    }

    const asked = filters(url.searchParams)
    const named = pageOfMarkdown(url.pathname)
    const page = named ?? url.pathname
    const markdown = named !== undefined || wantsMarkdown(request.headers.get('accept'))
    const key = `${dataVersion()}:${dayOf()}:${markdown ? 'markdown' : 'page'}:${page}${asked}`
    const kept = cache.get(key)
    if (kept) return send(cache, request, kept, true)

    const response = await render(
      new Request(new URL(`${page}${asked}`, url), {
        headers: { accept: request.headers.get('accept') ?? '*/*' },
      }),
    )
    const headers: Record<string, string> = {
      ...securityHeaders,
      ...Object.fromEntries(response.headers),
      'cache-control': revalidateCache,
      [EDGE_CACHE]: markdown && named === undefined ? 'no-store' : edgeForever,
    }
    let body = new Uint8Array(await response.arrayBuffer())
    if (isPage(headers['content-type'])) {
      const html = new TextDecoder().decode(body)
      const dataset = markdown ? undefined : datasetOf(page)
      if (markdown) body = written(html, page)
      else if (dataset) body = new TextEncoder().encode(described(html, dataset))
      Object.assign(headers, headersOf(page, markdown, html))
      if (response.status !== 200) delete headers['link']
    }
    if (named !== undefined && headers['location']) headers['location'] = inMarkdown(headers['location'])
    if (response.status !== 200) {
      return new Response(request.method === 'HEAD' ? null : body, {
        status: response.status,
        headers: { ...headers, 'cache-control': 'no-store', [EDGE_CACHE]: 'no-store' },
      })
    }
    return send(cache, request, cache.put(key, response.status, headers, body), false)
  }
}

/** Asks for one page after the other, so that no reader is the first one to wait for it. */
async function warm(handle: (request: Request) => Promise<Response>, paths: string[]): Promise<void> {
  const [path, ...rest] = paths
  if (path === undefined) return
  await handle(new Request(new URL(path, LOCAL), { headers: { 'accept-encoding': 'br' } }))
  return warm(handle, rest)
}

if (import.meta.main) {
  const handle = await createHandler()
  const server = Bun.serve({
    hostname: process.env['HOST'] || '0.0.0.0',
    port: Number(process.env['PORT'] || 3000),
    fetch: handle,
  })
  console.log(`bench site on :${server.port}`)
  const map = await (await handle(new Request(new URL('/sitemap.xml', LOCAL)))).text()
  const paths = [...map.matchAll(/<loc>[a-z]+:\/\/[^/<]+([^<]*)<\/loc>/g)].map(([, path]) => path || '/')
  void warm(handle, paths).then(() => console.log(`${paths.length} pages are ready`))
  for (const signal of ['SIGTERM', 'SIGINT'] as const)
    process.once(signal, () => {
      void Promise.race([server.stop(), Bun.sleep(DRAIN_MS)]).then(() => process.exit(0))
    })
}
