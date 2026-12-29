import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

await up(8983, '/solr/admin/info/system')
const a = (p, o) => ask(8983, '/solr' + p, o)
await a('/admin/cores?action=CREATE&name=shop&configSet=_default&instanceDir=shop')
await pause(900, 2500)
await a('/admin/cores?action=CREATE&name=shop&configSet=_default&instanceDir=shop')
await a('/admin/cores?action=CREATE&name=old&configSet=none')
for (let i = 0; i < 8; i++) {
  await a('/shop/update?commit=true', { method: 'POST', body: JSON.stringify([{ id: id(), sum_i: i === 5 ? 'many' : i }]), headers: { 'content-type': 'application/json' } })
  await a('/shop/select?q=' + pick(['*:*', 'sum_i:3', 'nofield:3', 'id:[']))
  await pause(300, 1800)
}
await a('/admin/cores?action=UNLOAD&core=shop')
