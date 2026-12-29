import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await pause(9000)
const stop = serve(9001, () => pick([200, 200, 500, 404]))
await pause(16000)
stop()
await pause(9000)
process.exit()
