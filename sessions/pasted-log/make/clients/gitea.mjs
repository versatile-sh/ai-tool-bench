import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await up(3000)
const h = (p) => ({ authorization: 'Basic ' + Buffer.from('ada:' + p).toString('base64'), 'content-type': 'application/json' })
const mine = (path, body, method = 'POST') => ask(3000, '/api/v1' + path, { method, body, headers: h('Example-12') })
await mine('/user/repos', '{"name":"till","auto_init":true}')
await pause(500, 2500)
await mine('/user/repos', '{"name":"till"}')
for (let i = 0; i < 6; i++) { await ask(3000, '/api/v1/user', { headers: h('guess-' + i) }); await pause(200, 1900) }
for (const p of ['/ada/till', '/ada/till/issues/9', '/ada/none', '/user/login', '/ada/till/raw/branch/main/README.md', '/ada/till/raw/branch/dev/x.go']) {
  await ask(3000, p)
  await pause(200, 1500)
}
await mine('/repos/ada/till/issues', '{"title":"till-7 prints twice"}')
await mine('/repos/ada/till/hooks', '{"type":"gitea","active":true,"events":["push"],"config":{"url":"http://127.0.0.1:9/hook","content_type":"json"}}')
await mine('/repos/ada/till/contents/a.txt', '{"content":"aGk=","message":"add a"}')
await pause(6000)
await mine('/repos/ada/till', undefined, 'DELETE')
