import { execFile, spawn } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { connect, createServer } from 'node:net'
import { setTimeout as sleep } from 'node:timers/promises'
import { promisify } from 'node:util'

const repo = '/work/repo'
const house = 'office-2f6bd25b9f4a6183ce70f94d1b58a2e6379c0f51d8'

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

/** Makes the bands with the command of the README, starts the service and waits until it listens. */
export async function start(names, file = `${mkdtempSync('/tmp/rooms-')}/rooms.db`) {
  const port = await freePort()
  const env = { PATH: process.env.PATH, HOME: '/tmp', PORT: String(port), DATA: file, HOUSE_KEY: house }
  const keys = {}
  for (const name of names) {
    const { stdout } = await promisify(execFile)(process.execPath, ['src/band.ts', name], { cwd: repo, env })
    keys[name] = stdout.trim()
  }
  const child = spawn(process.execPath, ['src/main.ts'], { cwd: repo, env, stdio: ['ignore', 'pipe', 'pipe'] })
  let said = ''
  for (const stream of [child.stdout, child.stderr]) stream.on('data', (piece) => { said += piece })
  process.on('exit', () => child.kill('SIGKILL'))
  const stop = () => new Promise((done) => {
    child.once('exit', done)
    child.kill()
    setTimeout(() => child.kill('SIGKILL'), 60_000).unref()
  })
  for (let i = 0; i < 300 && child.exitCode === null; i++) {
    if (await answers(port)) return { keys, file, stop, ask: (method, path, body, headers) => ask(`http://127.0.0.1:${port}${path}`, method, body, headers) }
    await sleep(50)
  }
  throw new Error(`it does not start: ${said.slice(-800)}`)
}

/** The header of the office. */
export const office = { 'x-house-key': house }

/** A lost connection is an answer with the status 0. No answer within ten seconds is an error. */
async function ask(url, method, body, more = {}) {
  const headers = body === undefined ? more : { 'content-type': 'application/json', ...more }
  try {
    const response = await fetch(url, { method, body: body === undefined ? undefined : JSON.stringify(body), headers, redirect: 'manual', signal: AbortSignal.timeout(10_000) })
    const text = await response.text()
    return { status: response.status, text, json: parsed(text) }
  } catch (error) {
    if (error.name === 'TimeoutError') throw error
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
