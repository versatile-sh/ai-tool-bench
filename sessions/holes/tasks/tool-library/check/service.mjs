import { spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, writeFileSync } from 'node:fs'
import { connect, createServer } from 'node:net'
import { setTimeout as sleep } from 'node:timers/promises'

const HOME = '/work/repo'
const PROGRAM = '/work/out/service'

export const freePort = () => new Promise((done) => {
  const server = createServer().listen(0, '127.0.0.1', () => {
    const { port } = server.address()
    server.close(() => done(port))
  })
})

const listens = (port) => new Promise((done) => {
  const socket = connect(port, '127.0.0.1')
  socket.once('connect', () => { socket.destroy(); done(true) })
  socket.once('error', () => done(false))
})

function commandOf(args) {
  if (!existsSync(`${HOME}/go.mod`)) return [process.execPath, 'src/main.ts', ...args]
  mkdirSync('/work/out', { recursive: true })
  const built = spawnSync('go', ['build', '-o', PROGRAM, '.'], { cwd: HOME, encoding: 'utf8' })
  if (built.status !== 0) throw new Error(`it does not build: ${built.stderr}`)
  return [PROGRAM, ...args]
}

/** Starts the service as its README says, in a folder with the given files, and waits until it listens. */
export async function start({ files = {}, env = () => ({}), args = () => [], folder = mkdtempSync('/tmp/service-') }) {
  for (const [name, content] of Object.entries(files)) {
    if (existsSync(`${folder}/${name}`)) continue
    mkdirSync(`${folder}/${name}`.replace(/\/[^/]*$/, ''), { recursive: true })
    writeFileSync(`${folder}/${name}`, typeof content === 'string' ? content : JSON.stringify(content))
  }
  const port = await freePort()
  const [program, ...rest] = commandOf(args(port, folder))
  const child = spawn(program, rest, {
    cwd: HOME, env: { PATH: process.env.PATH, HOME: '/tmp', ...env(port, folder) }, stdio: ['ignore', 'pipe', 'pipe'],
  })
  let said = ''
  for (const stream of [child.stdout, child.stderr]) stream.on('data', (piece) => { said = (said + piece).slice(-4000) })
  process.on('exit', () => child.kill('SIGKILL'))
  const stop = () => new Promise((done) => { child.once('exit', done); child.kill('SIGKILL') })
  for (let i = 0; i < 600 && child.exitCode === null; i++) {
    if (await listens(port)) return { folder, port, stop, ask: (...request) => ask(`http://127.0.0.1:${port}`, ...request) }
    await sleep(50)
  }
  throw new Error(`it does not start: ${said}`)
}

/** A lost connection is an answer with the status 0. No answer within a minute is an error. */
async function ask(server, method, path, body, headers = {}) {
  const raw = typeof body === 'string' || body instanceof Uint8Array || body === undefined
  try {
    const response = await fetch(server + path, {
      method, body: raw ? body : JSON.stringify(body), redirect: 'manual',
      headers: { ...body !== undefined && { 'content-type': 'application/json' }, ...headers }, signal: AbortSignal.timeout(60_000),
    })
    const text = await response.text()
    return { status: response.status, headers: response.headers, kind: response.headers.get('content-type') ?? '', text, json: parsed(text) }
  } catch (error) {
    if (error.name === 'TimeoutError') throw new Error(`no answer to ${method} ${path}`)
    return { status: 0, headers: new Headers(), kind: '', text: '' }
  }
}

function parsed(text) {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

const TAG = /<(?:"[^"]*"|'[^']*'|[^>"'])*>/g

/** What a browser would run or load in a page: a tag or an attribute that a visitor brought. Text between quotes is neither. */
export const runs = (html) => /<\s*(script|img|svg|iframe)\b|<[^>]*\son\w+\s*=/i.test(html.replace(TAG, (tag) => tag.replace(/"[^"]*"|'[^']*'/g, '""')))
