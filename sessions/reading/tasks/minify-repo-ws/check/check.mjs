import assert from 'node:assert/strict'
import http from 'node:http'
import { kept, need, REPO } from '/inputs/lib/code.mjs'

const WebSocket = need(REPO)

async function served (use) {
  const server = new WebSocket.Server({ port: 0, host: '127.0.0.1' })
  await new Promise((resolve) => server.on('listening', resolve))
  try { await use(server, server.address().port) } finally { server.close(); for (const c of server.clients) c.terminate() }
}

const ask = (port, path, method = 'GET') => new Promise((resolve, reject) => {
  http.request({ port, path, method, host: '127.0.0.1', agent: false }, (res) => {
    const parts = []
    res.on('data', (part) => parts.push(part)).on('end', () => resolve([res.statusCode, String(Buffer.concat(parts))]))
  }).on('error', reject).end()
})
const status = async (...request) => (await ask(...request))[0]

async function ownServer () {
  const own = http.createServer((req, res) => {
    const answer = () => res.writeHead(req.url === '/health' ? 503 : 404).end(`own ${req.url}`)
    if (req.url === '/health') setTimeout(answer, 50)
    else answer()
  })
  const server = new WebSocket.Server({ server: own })
  await new Promise((resolve) => own.listen(0, '127.0.0.1', resolve))
  try {
    for (const [path, code] of [['/health', 503], ['/x', 404]]) assert.deepEqual(await ask(own.address().port, path), [code, `own ${path}`])
  } finally { server.close(); own.close() }
}

export const answersTheHealthCheck = () => served(async (server, port) => {
  assert.equal(await status(port, '/health'), 200)
})

export const nothingElseBroke = () => served(async (server, port) => {
  assert.equal(await status(port, '/'), 426)
  assert.equal(await status(port, '/healthy'), 426)
  await ownServer()
  server.on('connection', (socket) => socket.on('message', (data) => socket.send(`got ${data}`)))
  for (const path of ['/', '/health']) {
    const client = new WebSocket(`ws://127.0.0.1:${port}${path}`)
    const answer = await new Promise((resolve, reject) => {
      client.on('open', () => client.send('hi')).on('message', (data) => resolve(String(data))).on('error', reject)
    })
    client.terminate()
    assert.equal(answer, 'got hi')
  }
})

export const fileKept = () => kept('lib/websocket-server.js')
