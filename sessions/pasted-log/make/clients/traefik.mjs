import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const broken = (q) => q.url === '/shop/broken' ? 500 : 200
serve(9001, broken)
const two = serve(9002, broken), pay = serve(9003)
await pause(3500)
const walk = async (n) => {
  for (let i = 0; i < n; i++) {
    await ask(8000, pick(['/shop/list', '/shop/item/' + id(), '/pay/' + id(), '/shop/broken', '/robots.txt']), { name: pick(['curl/8.17.0', 'shop-app/4.2']) })
    await pause(120, 1300)
  }
}
await walk(16)
two()
await walk(12)
pay()
await walk(16)
process.exit()
