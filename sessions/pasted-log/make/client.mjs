// Helpers of the clients: a request that never throws, a pause, and ids and pauses that a seed fixes.
import net from 'node:net'
import http from 'node:http'

let seed = Number(process.env.SEED || 1)
export const random = (most) => { seed = (seed * 48271) % 2147483647; return seed % most }
export const id = () => Array.from({ length: 12 }, () => random(16).toString(16)).join('')
export const pause = (from, to = from) => new Promise((done) => setTimeout(done, from + random(to - from + 1)))
export const pick = (list) => list[random(list.length)]

export async function ask (port, path, { method = 'GET', body, headers = {}, name = 'curl/8.17.0' } = {}) {
  try {
    const got = await fetch(`http://127.0.0.1:${port}${path}`, { method, body, headers: { 'user-agent': name, ...headers }, redirect: 'manual', signal: AbortSignal.timeout(8000) })
    return { code: got.status, text: await got.text(), headers: got.headers }
  } catch (error) { return { code: 0, text: String(error), headers: new Headers() } }
}

export async function up (port, path = '/', most = 120) {
  for (let i = 0; i < most; i++) { if ((await ask(port, path)).code) return; await pause(1000) }
  throw new Error('nothing answers at ' + port)
}

export const raw = (port, words, stay = 300) => new Promise((done) => {
  const line = net.connect(port, '127.0.0.1', async () => {
    for (const word of words) { line.write(word); await pause(60) }
    setTimeout(() => line.destroy(), stay)
  })
  line.on('data', () => {}); line.on('error', () => done()); line.on('close', () => done())
})

export const serve = (port, answer = () => 200, late = () => 0) => {
  const h = http.createServer((q, a) => { q.resume(); setTimeout(() => { a.statusCode = answer(q); a.end('ok') }, late(q)) })
  h.listen(port, '127.0.0.1')
  return () => { h.closeAllConnections(); h.close() }
}
