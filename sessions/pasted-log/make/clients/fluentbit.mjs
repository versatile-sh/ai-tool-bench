import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

serve(9001, () => pick([200, 200, 500, 429]))
await pause(26000)
process.exit()
