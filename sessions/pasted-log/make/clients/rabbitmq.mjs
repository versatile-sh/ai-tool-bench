import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const hello = Buffer.from([65, 77, 81, 80, 0, 0, 9, 1])
for (let i = 0; i < 6; i++) { await raw(5672, [hello], 200 + random(900)); await pause(300, 1800) }
await raw(5672, ['GET / HTTP/1.1\r\n\r\n'])
