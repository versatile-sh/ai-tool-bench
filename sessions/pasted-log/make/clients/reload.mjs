import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await ask(9090, '/-/reload', { method: 'POST' })
await ask(9090, '/api/v1/query?query=sum(up')
