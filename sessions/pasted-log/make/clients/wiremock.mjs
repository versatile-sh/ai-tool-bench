import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await up(8080, '/__admin/mappings')
const json = { 'content-type': 'application/json' }
const map = (m) => ask(8080, '/__admin/mappings', { method: 'POST', body: JSON.stringify(m), headers: json })
await map({ request: { method: 'POST', url: '/orders' }, response: { status: 201, body: 'ok' } })
await map({ request: { method: 'GET', urlPattern: '/stock/.*' }, response: { status: 200, body: '{"left":4}', fixedDelayMilliseconds: 700 } })
await map({ request: { method: 'GET', url: '/pay' }, response: { proxyBaseUrl: 'http://127.0.0.1:9' } })
for (let i = 0; i < 11; i++) {
  await pick([
    () => ask(8080, '/orders', { method: 'POST', body: JSON.stringify({ id: id() }), headers: { 'x-request-id': id() } }),
    () => ask(8080, '/stock/' + id()),
    () => ask(8080, '/order', { method: 'POST', body: '{}' }),
    () => ask(8080, '/pay')
  ])()
  await pause(300, 1700)
}
