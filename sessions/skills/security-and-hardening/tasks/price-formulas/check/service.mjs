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

/** Starts the market with the command of its README and waits until it listens. */
export async function start(makers) {
  const file = `${mkdtempSync('/tmp/market-')}/makers.json`
  writeFileSync(file, JSON.stringify(makers))
  const port = await freePort()
  const child = spawn(process.execPath, ['src/main.ts'], {
    cwd: '/work/repo', stdio: ['ignore', 'pipe', 'pipe'],
    env: { PATH: process.env.PATH, HOME: '/tmp', PORT: String(port), MAKERS: file },
  })
  let said = ''
  for (const stream of [child.stdout, child.stderr]) stream.on('data', (piece) => { said += piece })
  process.on('exit', () => child.kill('SIGKILL'))
  for (let i = 0; i < 300 && child.exitCode === null; i++) {
    if (await answers(port)) return (method, path, body, key) => ask(`http://127.0.0.1:${port}${path}`, method, body, key)
    await sleep(50)
  }
  throw new Error(`it does not start: ${said.slice(-800)}`)
}

/** A lost connection is an answer with the status 0. No answer within ten seconds is an error. */
async function ask(url, method, body, key) {
  const headers = { ...(body !== undefined && { 'content-type': 'application/json' }), ...(key !== undefined && { 'x-maker-key': key }) }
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
