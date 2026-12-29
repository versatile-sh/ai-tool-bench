import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await up(80, '/health')
const h = (p) => ({ authorization: 'Basic ' + Buffer.from('admin:' + p).toString('base64'), 'content-type': 'application/json' })
const token = JSON.parse((await ask(80, '/application', { method: 'POST', body: '{"name":"till"}', headers: h('admin') })).text).token
for (let i = 0; i < 40; i++) {
  const good = random(5) > 0
  await ask(80, '/message?token=' + (good ? token : 'A' + id()), { method: 'POST', body: random(7) ? `{"title":"till ${random(9)}","message":"${id()}"}` : '{"title":1', headers: { 'content-type': 'application/json' } })
  if (random(4) === 0) await ask(80, pick(['/message', '/client', '/stream', '/application/99/message', '/version']), { headers: h(pick(['admin', 'guess'])) })
  await pause(100, 1500)
}
