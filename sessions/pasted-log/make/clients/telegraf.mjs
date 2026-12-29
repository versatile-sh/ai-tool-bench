import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

serve(9003, () => pick([200, 200, 200, 502]))
for (let i = 0; i < 7; i++) {
  await ask(8186, '/telegraf', { method: 'POST', body: pick(['till sum=3', 'till sum=', 'door,n=2 open=1i']) + '\n' })
  await pause(900, 4200)
}
process.exit()
