import { spawn } from 'node:child_process'
import { existsSync, mkdtempSync, readdirSync, readFileSync } from 'node:fs'
import { connect, createServer } from 'node:net'
import { setTimeout as sleep } from 'node:timers/promises'

const freePort = () => new Promise((done) => {
  const server = createServer().listen(0, '127.0.0.1', () => {
    const { port } = server.address()
    server.close(() => done(port))
  })
})

const answers = (port) => new Promise((done) => {
  const socket = connect(port, '127.0.0.1')
  socket.once('connect', () => { socket.destroy(); done(true) })
  socket.once('error', () => done(false))
})

export const newFolder = () => mkdtempSync('/tmp/club-')

/** Starts the service as the README says and waits until it listens. */
export async function start(folder = newFolder()) {
  const port = await freePort()
  const env = { PATH: process.env.PATH, HOME: '/tmp', PORT: String(port), DATA: `${folder}/club.db`, OUTBOX: `${folder}/outbox` }
  const child = spawn(process.execPath, ['src/main.ts'], { cwd: '/work/repo', env, stdio: ['ignore', 'pipe', 'pipe'] })
  let said = ''
  for (const stream of [child.stdout, child.stderr]) stream.on('data', (piece) => { said = (said + piece).slice(-4000) })
  process.on('exit', () => child.kill('SIGKILL'))
  const stop = () => new Promise((done) => { child.once('exit', done); child.kill('SIGKILL') })
  for (let i = 0; i < 300 && child.exitCode === null; i++) {
    if (await answers(port)) return { folder, stop, mails: () => mails(`${folder}/outbox`), ask: (...request) => ask(`http://127.0.0.1:${port}`, ...request) }
    await sleep(50)
  }
  throw new Error(`it does not start: ${said}`)
}

const mails = (folder) => (existsSync(folder) ? readdirSync(folder) : []).filter((name) => name.endsWith('.mail')).map((name) => readFileSync(`${folder}/${name}`, 'utf8'))

/** A lost connection is an answer with the status 0. No answer within twenty seconds is an error. */
async function ask(server, method, path, body, headers = {}) {
  const text = body === undefined ? undefined : JSON.stringify(body)
  try {
    const response = await fetch(server + path, { method, body: text, headers: { ...headers, ...text && { 'content-type': 'application/json' } }, signal: AbortSignal.timeout(20_000) })
    const answer = await response.text()
    return { status: response.status, text: answer, json: parsed(answer) }
  } catch (error) {
    if (error.name === 'TimeoutError') throw new Error(`no answer to ${method} ${path}`)
    return { status: 0, text: '' }
  }
}

function parsed(text) {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}
