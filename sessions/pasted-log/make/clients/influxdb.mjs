import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const h = { authorization: 'Token example-token' }
const write = (body, bucket = 'sales', headers = h) => ask(8086, `/api/v2/write?org=shop&bucket=${bucket}`, { method: 'POST', body, headers })
const query = (q) => ask(8086, '/api/v2/query?org=shop', { method: 'POST', body: q, headers: { ...h, 'content-type': 'application/vnd.flux' } })
for (let i = 0; i < 9; i++) { await write(`till,shop=s${random(4)} sum=${random(900)}`); await pause(200, 1500) }
await write('till,shop=s1 sum="many"')
await pause(300, 1900)
await write('till sum')
await write('till sum=1', 'returns')
await write('till sum=1', 'sales', { authorization: 'Token wrong' })
await pause(400, 1500)
await query('from(bucket:"sales") |> range(start:-1h) |> mean()')
await query('from(bucket:"sales" |> range(')
await query('from(bucket:"gone") |> range(start:-1h)')
await pause(900, 2500)
await write('till sum=3 1')
