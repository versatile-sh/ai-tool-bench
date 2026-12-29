import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const late = (q) => q.url.includes('slow') ? 2500 : 0
const one = serve(9001, undefined, late), two = serve(9002, undefined, late)
await pause(4500)
const walk = async (n) => {
  for (let i = 0; i < n; i++) {
    const path = pick(['/orders/' + id(), '/orders/' + id(), '/orders/slow/' + id(), '/mail/' + id(), '/login'])
    await ask(10000, path, { method: pick(['GET', 'GET', 'POST']), name: pick(['till/7.1', 'shop-app/4.2']) })
    await pause(150, 1700)
  }
}
await walk(16)
two()
await walk(14)
one()
await walk(12)
await ask(9901, '/quitquitquit', { method: 'POST' })
process.exit()
