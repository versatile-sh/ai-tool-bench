import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const b = (s) => Buffer.from(s).toString('base64')
for (let i = 0; i < 34; i++) {
  await ask(2379, '/v3/kv/put', { method: 'POST', body: JSON.stringify({ key: b('/jobs/' + id()), value: b('x'.repeat(90000 + random(9000))) }) })
  await pause(100, 900)
}
await ask(2379, '/v3/kv/range', { method: 'POST', body: JSON.stringify({ key: b('/jobs'), range_end: b('/jobt') }) })
