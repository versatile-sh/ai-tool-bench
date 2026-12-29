import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const x = (host, more = {}) => ({ 'x-forwarded-proto': 'https', 'x-forwarded-host': host, 'x-forwarded-for': '203.0.113.' + (10 + random(4)), 'content-type': 'application/json', ...more })
const login = async (username, password) => (await ask(9091, '/api/firstfactor', { method: 'POST', body: JSON.stringify({ username, password, keepMeLoggedIn: false }), headers: x('auth.example.com') })).headers.get('set-cookie')?.split(';')[0]
const go = (host, cookie) => ask(9091, '/api/verify', { headers: x(host, { 'x-original-url': `https://${host}/list`, 'x-forwarded-uri': '/list', 'x-forwarded-method': 'GET', ...(cookie ? { cookie } : {}) }) })
await up(9091, '/api/health')
const good = await login('ada', 'example-1')
await pause(400, 1800)
await go('till.example.com', good)
await go('open.example.com')
await go('till.example.com')
await go('stock.example.com', good)
await pause(600, 2600)
for (let i = 0; i < 5; i++) { await login('bo', 'guess-' + i); await pause(400, 2200) }
await login('eve', 'x')
await pause(11000)
await go('till.example.com', await login('bo', 'example-1'))
