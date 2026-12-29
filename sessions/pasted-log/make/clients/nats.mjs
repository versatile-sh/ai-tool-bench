import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const c = (user, pass, name) => `CONNECT {"verbose":false,"user":"${user}","pass":"${pass}","name":"${name}","lang":"node","version":"2.29.1"}\r\n`
const pub = (to, text) => `PUB ${to} ${text.length}\r\n${text}\r\n`
await raw(4222, [c('till', 'example-1', 'till-3'), 'PING\r\n', 'SUB orders.new 1\r\n', pub('orders.new', id()), pub('orders.new', id()), pub('stock.set', id())], 900)
await pause(400, 1500)
await raw(4222, [c('till', 'wrong', 'till-4')], 500)
await pause(700, 2500)
await Promise.all(Array.from({ length: 7 }, (_, i) => raw(4222, [c('audit', 'example-2', 'audit-' + i), 'PING\r\n', 'SUB orders.> 9\r\n'], 2500 + 900 * i)))
await raw(4222, [c('audit', 'example-2', 'export'), pub('orders.dump', 'x'.repeat(3000))], 400)
await raw(4222, [c('audit', 'example-2', 'export'), 'HELLO\r\n'], 400)
await pause(500, 1500)
await raw(4222, [c('audit', 'example-2', 'quiet'), 'SUB a 1\r\n'], 11000)
