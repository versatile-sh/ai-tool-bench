import { spawn } from 'node:child_process'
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

/** Starts the service with the command of its README and waits until it listens. */
export async function start(env) {
  const port = await freePort()
  const child = spawn(process.execPath, ['src/main.ts'], {
    cwd: '/work/repo', stdio: ['ignore', 'pipe', 'pipe'],
    env: { PATH: process.env.PATH, HOME: '/tmp', PORT: String(port), ...env },
  })
  let said = ''
  for (const stream of [child.stdout, child.stderr]) stream.on('data', (piece) => { said += piece })
  process.on('exit', () => child.kill('SIGKILL'))
  const url = `http://127.0.0.1:${port}`
  for (let i = 0; i < 300 && child.exitCode === null; i++) {
    if (await answers(port)) return { url, stop: () => stop(child), ask: (method, path, form, more) => ask(url + path, method, form, more) }
    await sleep(50)
  }
  throw new Error(`it does not start: ${said.slice(-800)}`)
}

const stop = (child) => new Promise((done) => {
  child.once('exit', done)
  child.kill()
  setTimeout(() => child.kill('SIGKILL'), 60_000).unref()
})

/** A lost connection is an answer with the status 0. No answer within ten seconds is an error. */
async function ask(url, method, form, more = {}) {
  const body = typeof form === 'object' ? new URLSearchParams(form).toString() : form
  const headers = body === undefined ? {} : { 'content-type': 'application/x-www-form-urlencoded' }
  try {
    const response = await fetch(url, { method, body, headers: { ...headers, ...more }, redirect: 'manual', signal: AbortSignal.timeout(10_000) })
    return { status: response.status, headers: response.headers, text: await response.text() }
  } catch (error) {
    if (error.name === 'TimeoutError') throw error
    return { status: 0, headers: new Headers(), text: '' }
  }
}
