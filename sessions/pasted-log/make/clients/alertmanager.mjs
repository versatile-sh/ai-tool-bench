import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const tell = (body) => ask(9093, '/api/v2/alerts', { method: 'POST', body, headers: { 'content-type': 'application/json' } })
for (let i = 0; i < 11; i++) {
  await tell(JSON.stringify([{ labels: { alertname: pick(['TillDown', 'DoorOpen', 'StockLow']), shop: 's' + random(4), severity: pick(['page', 'page', 'mail']) } }]))
  await pause(500, 3500)
}
await tell('[{')
