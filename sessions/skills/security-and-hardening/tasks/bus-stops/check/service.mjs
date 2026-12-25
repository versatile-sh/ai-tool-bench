import { spawn } from 'node:child_process'
import { mkdtempSync, writeFileSync } from 'node:fs'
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

/** Starts the service with a plan, as the README says, and waits until it listens. */
export async function start(plan) {
  const port = await freePort()
  const file = `${mkdtempSync('/tmp/bus-')}/plan.json`
  writeFileSync(file, JSON.stringify(plan))
  const env = { PATH: process.env.PATH, HOME: '/tmp', PORT: String(port), PLAN: file }
  const child = spawn(process.execPath, ['--max-old-space-size=100', 'src/main.ts'], { cwd: '/work/repo', env, stdio: ['ignore', 'pipe', 'pipe'] })
  let said = ''
  for (const stream of [child.stdout, child.stderr]) stream.on('data', (piece) => { said = (said + piece).slice(-4000) })
  process.on('exit', () => child.kill('SIGKILL'))
  for (let i = 0; i < 300 && child.exitCode === null; i++) {
    if (await answers(port)) return { port, ask: (method, path, body) => ask(`http://127.0.0.1:${port}${path}`, method, body) }
    await sleep(50)
  }
  throw new Error(`it does not start: ${said}`)
}

/** A lost connection is an answer with the status 0. No answer within eight seconds is an error. */
async function ask(url, method, body) {
  const text = typeof body === 'string' || body === undefined ? body : JSON.stringify(body)
  try {
    const response = await fetch(url, { method, body: text, headers: text === undefined ? {} : { 'content-type': 'application/json' }, signal: AbortSignal.timeout(8000) })
    const answer = await response.text()
    return { status: response.status, text: answer, json: parsed(answer) }
  } catch (error) {
    if (error.name === 'TimeoutError') throw new Error(`no answer to ${method} ${url.slice(0, 120)}`)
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
