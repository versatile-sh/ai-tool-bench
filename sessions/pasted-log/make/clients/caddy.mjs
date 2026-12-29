import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const answer = (q) => q.url.includes('refund') ? 503 : 200
const one = serve(9001, answer), two = serve(9002, answer)
await pause(5500)
const walk = async (n) => {
  for (let i = 0; i < n; i++) {
    await ask(8080, pick(['/api/orders/', '/api/refund/', '/']) + id(), { headers: { 'x-request-id': id() } })
    await pause(150, 1500)
  }
}
await walk(9)
one()
await walk(8)
two()
await walk(6)
serve(9001, answer)
await pause(6000)
await walk(4)
process.exit()
