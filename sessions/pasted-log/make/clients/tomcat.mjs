import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await up(8080)
await ask(8080, '/shop/')
await raw(8080, ['GET /shop/?a=[1] HTTP/1.1\r\nHost: x\r\n\r\n'])
await raw(8080, [Buffer.from([22, 3, 1, 2, 0, 1, 0, 1, 252, 3, 3])])
