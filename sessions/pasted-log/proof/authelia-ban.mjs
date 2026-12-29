import { ask, up, pause } from '/make/client.mjs'

const headers = (last) => ({ 'x-forwarded-proto': 'https', 'x-forwarded-host': 'auth.example.com', 'x-forwarded-for': '203.0.113.' + last, 'content-type': 'application/json' })
const login = async (username, password, last) => {
  const got = await ask(9091, '/api/firstfactor', { method: 'POST', body: JSON.stringify({ username, password, keepMeLoggedIn: false }), headers: headers(last) })
  console.log(new Date().toISOString(), username, password === 'example-1' ? 'right password' : 'wrong password', got.code)
}
await up(9091, '/api/health')
for (let i = 0; i < 2; i++) { await login('ada', 'guess-' + i, 10 + i); await pause(1000) }
await login('ada', 'example-1', 12)
for (let i = 0; i < 3; i++) { await login('bo', 'guess-' + i, 10 + i); await pause(1000) }
await login('bo', 'example-1', 13)
await pause(5000)
await login('bo', 'example-1', 13)
await pause(5000)
await login('bo', 'example-1', 13)
