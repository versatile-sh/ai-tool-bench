import { ask, up, raw, serve, pause, id, pick, random } from '../client.mjs'

const { createHash } = await import('node:crypto')
const sum = (t) => 'sha256:' + createHash('sha256').update(t).digest('hex')
for (const name of ['shop/web', 'shop/till']) {
  await ask(5000, '/v2/')
  const body = id()
  await ask(5000, `/v2/${name}/blobs/${sum(body)}`, { method: 'HEAD' })
  const to = (await ask(5000, `/v2/${name}/blobs/uploads/`, { method: 'POST', name: 'docker/29.1' })).headers.get('location')?.replace(/^http:..[^/]*/, '')
  await ask(5000, `${to}&digest=${name === 'shop/web' ? sum(body) : sum('other')}`, { method: 'PUT', body, headers: { 'content-type': 'application/octet-stream' } })
  await pause(600, 2600)
}
await ask(5000, '/v2/shop/web/manifests/4.2.0')
await pause(500, 2000)
await ask(5000, '/v2/shop/web/manifests/4.2.1', { method: 'PUT', body: '{"schemaVersion":2}', headers: { 'content-type': 'application/vnd.oci.image.manifest.v1+json' } })
await ask(5000, '/v2/shop/till/tags/list')
