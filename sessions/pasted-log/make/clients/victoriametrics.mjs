import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await ask(8428, '/api/v1/import/prometheus', { method: 'POST', body: 'till_sum{shop="s1" 4\ntill_sum 5' })
await pause(900, 2900)
for (let i = 0; i < 6; i++) {
  await ask(8428, '/write', { method: 'POST', body: pick(['till sum=', 'till,shop sum=3', 'till,shop=s2 sum=x']) + '\n' })
  await pause(300, 1900)
}
await ask(8428, '/api/v1/query?query=sum(till_sum')
await ask(8428, '/api/v1/query_range?query=till&start=5&end=1')
