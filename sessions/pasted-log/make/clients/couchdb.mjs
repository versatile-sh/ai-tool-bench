import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const h = (p = 'Example-12') => ({ authorization: 'Basic ' + Buffer.from('ada:' + p).toString('base64'), 'content-type': 'application/json' })
const put = (p, body) => ask(5984, p, { method: 'PUT', body, headers: h() })
for (const n of ['_users', '_replicator', 'orders', 'orders']) { await put('/' + n); await pause(300, 1500) }
for (let i = 0; i < 14; i++) {
  const d = '/orders/' + id()
  await put(d, '{"sum":3}')
  if (i % 3 === 0) await put(d, '{"sum":4}')
  if (i % 4 === 1) await ask(5984, d, { headers: h('guess') })
  if (i % 5 === 2) await ask(5984, '/orders/' + id(), { headers: h() })
  await pause(150, 1400)
}
await put('/orders/_design/sums', '{"views":{"bad":{"map":"function (doc) { emit(doc.a.b) }"}}}')
await ask(5984, '/orders/_design/sums/_view/bad', { headers: h() })
await pause(500, 1500)
await ask(5984, '/orders/_find', { method: 'POST', body: '{"selector":', headers: h() })
await ask(5984, '/_replicate', { method: 'POST', body: '{"source":"http://127.0.0.1:9/orders","target":"http://127.0.0.1:5984/copy"}', headers: h() })
await ask(5984, '/orders', { method: 'DELETE', headers: h() })
await ask(5984, '/orders', { headers: h() })
