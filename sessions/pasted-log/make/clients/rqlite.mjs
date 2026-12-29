import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const run = (sql) => ask(4001, '/db/execute', { method: 'POST', body: JSON.stringify([sql]), headers: { 'content-type': 'application/json' } })
await up(4001, '/status')
await run('create table till (id text primary key, sum int)')
for (let i = 0; i < 8; i++) { await run(`insert into till values ('${id()}', ${random(90)})`); await pause(200, 1200) }
await run('insert into tilt values (1)')
await ask(4001, '/db/load', { method: 'POST', body: 'not sql' })
await ask(4001, '/remove', { method: 'DELETE', body: '{"id":"node-9"}' })
await ask(4001, '/snapshot', { method: 'POST' })
