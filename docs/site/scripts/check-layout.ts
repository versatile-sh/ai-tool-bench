import { existsSync, mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { createHandler } from '../src/main.ts'
import { suites } from '../src/suites.ts'

/** Draws every summary page of every tool in a headless browser and fails where a part leaves its column. */
const WIDTHS = [1440, 1280, 390]
const TABS = 4
/** How long one page may take to load and to be read, before it counts as a failure. */
const PATIENCE_MS = 180_000

const program = process.env['CHROME'] ?? Bun.which('chromium') ?? Bun.which('google-chrome')
if (!program) throw new Error('No Chromium or Chrome found: set CHROME to its program')

/** The fields of the answers of the browser that are read here. */
type Answer = { targetId?: string; sessionId?: string; result?: { value?: string[] } }

type Message = { id?: number; method?: string; sessionId?: string; result?: Answer }

/** Runs inside the page: each part of a comparison row that reaches past its column, and a page too wide. */
async function spills(): Promise<string[]> {
  if (location.href === 'about:blank') return ['the page did not load']
  await document.fonts.ready
  const rows = [...document.querySelectorAll('.y-row')].flatMap((row) =>
    [...row.querySelectorAll('.y-name, .y-figure, .y-look')].flatMap((cell) => {
      const box = cell.getBoundingClientRect()
      return [...cell.querySelectorAll('*')].flatMap((part) => {
        const { left, right, width } = part.getBoundingClientRect()
        const out = width > 1 && (right > box.right + 1 || left < box.left - 1)
        return out ? [`${cell.className} holds less than "${part.textContent?.trim().slice(0, 60)}"`] : []
      })
    }),
  )
  const wide = document.documentElement.scrollWidth - document.documentElement.clientWidth
  return wide > 0 ? [...rows, `the page is ${wide}px too wide`] : rows
}

const server = Bun.serve({ hostname: '127.0.0.1', port: 0, fetch: await createHandler() })
const profile = mkdtempSync(join(tmpdir(), 'bench-layout-'))
const browser = Bun.spawn(
  [
    program,
    '--headless=new',
    '--no-sandbox',
    '--disable-gpu',
    '--disable-dev-shm-usage',
    '--no-first-run',
    `--user-data-dir=${profile}`,
    '--remote-debugging-port=0',
    'about:blank',
  ],
  { stdout: 'ignore', stderr: 'ignore' },
)

async function address(tries = 100): Promise<string> {
  const file = join(profile, 'DevToolsActivePort')
  const [port, path] = existsSync(file) ? readFileSync(file, 'utf8').split('\n') : []
  if (port && path) return `ws://127.0.0.1:${port}${path}`
  if (tries === 0) throw new Error(`${program} did not open its port`)
  await Bun.sleep(100)
  return address(tries - 1)
}

const socket = new WebSocket(await address())
await new Promise((open) => socket.addEventListener('open', open))
const answers = new Map<number, (answer: Answer) => void>()
const loads = new Map<string, () => void>()
socket.addEventListener('message', (event) => {
  const { id, method, sessionId, result = {} }: Message = JSON.parse(String(event.data))
  if (id !== undefined) answers.get(id)?.(result)
  else if (method === 'Page.loadEventFired') loads.get(sessionId ?? '')?.()
})

let sent = 0
function send(method: string, params: object = {}, sessionId?: string): Promise<Answer> {
  const id = ++sent
  return new Promise((answer) => {
    answers.set(id, answer)
    socket.send(JSON.stringify({ id, method, params, sessionId }))
  })
}

async function openTab(): Promise<string> {
  const { targetId } = await send('Target.createTarget', { url: 'about:blank' })
  const { sessionId } = await send('Target.attachToTarget', { targetId, flatten: true })
  if (!sessionId) throw new Error('The browser opened no tab')
  await send('Page.enable', {}, sessionId)
  await send(
    'Emulation.setEmulatedMedia',
    { features: [{ name: 'prefers-reduced-motion', value: 'reduce' }] },
    sessionId,
  )
  return sessionId
}

async function late(): Promise<string[]> {
  await Bun.sleep(PATIENCE_MS)
  return ['the page did not load and answer in time']
}

async function read(tab: string, path: string, width: number): Promise<string[]> {
  await send(
    'Emulation.setDeviceMetricsOverride',
    { width, height: 900, deviceScaleFactor: 1, mobile: width < 600 },
    tab,
  )
  const loaded = new Promise<void>((done) => loads.set(tab, done))
  await send('Page.navigate', { url: new URL(path, server.url).href }, tab)
  await loaded
  const { result } = await send(
    'Runtime.evaluate',
    { expression: `(${spills.toString()})()`, awaitPromise: true, returnByValue: true },
    tab,
  )
  return result?.value ?? ['the page could not be measured']
}

const measure = async (tab: string, path: string, width: number): Promise<string[]> =>
  (await Promise.race([read(tab, path, width), late()])).map((one) => `${path} at ${width}: ${one}`)

const pages = suites.flatMap(({ id, tools }) =>
  Object.keys(tools).flatMap((tool) => [`/${id}/${tool}`, `/pt-br/${id}/${tool}`]),
)
const waiting = pages.flatMap((path) => WIDTHS.map((width) => ({ path, width })))

/** Renders a page once before the browser asks for it, so that no tab waits for a cold server. */
async function warm(path: string): Promise<string[]> {
  const answer = await fetch(new URL(path, server.url))
  await answer.arrayBuffer()
  return answer.ok ? [] : [`${path}: the server answered ${answer.status}`]
}

async function work(tab: string): Promise<string[]> {
  const next = waiting.shift()
  if (!next) return []
  const found = await measure(tab, next.path, next.width)
  const stuck = found.some((one) => one.endsWith('in time'))
  return [...found, ...(await work(stuck ? await openTab() : tab))]
}

const refused = (await Promise.all(pages.map(warm))).flat()
const tabs = await Promise.all(Array.from({ length: TABS }, openTab))
const failures = [...new Set([...refused, ...(await Promise.all(tabs.map(work))).flat()])].toSorted()

socket.close()
browser.kill()
await browser.exited
rmSync(profile, { recursive: true, force: true, maxRetries: 5 })
await server.stop(true)

for (const failure of failures) console.error(failure)
console.log(`${pages.length} pages at ${WIDTHS.length} widths, ${failures.length} parts out of their column`)
process.exit(failures.length > 0 ? 1 : 0)
