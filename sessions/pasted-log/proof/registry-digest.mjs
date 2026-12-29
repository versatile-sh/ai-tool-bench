import { createHash } from 'node:crypto'
import { ask, up } from '/make/client.mjs'

const sum = (t) => 'sha256:' + createHash('sha256').update(t).digest('hex')
const type = 'application/vnd.oci.image.manifest.v1+json'
const put = async (what, manifest) => {
  const got = await ask(5000, '/v2/shop/web/manifests/4.2.1', { method: 'PUT', body: JSON.stringify(manifest), headers: { 'content-type': type } })
  console.log(`${what}\n  ${got.code} ${got.text.trim()}`)
}
await up(5000, '/v2/')
const config = '{}'
const to = (await ask(5000, '/v2/shop/web/blobs/uploads/', { method: 'POST' })).headers.get('location').replace(/^http:..[^/]*/, '')
await ask(5000, `${to}&digest=${sum(config)}`, { method: 'PUT', body: config, headers: { 'content-type': 'application/octet-stream' } })
const names = (digest) => ({ schemaVersion: 2, mediaType: type, config: { mediaType: 'application/vnd.oci.image.config.v1+json', digest, size: 2 }, layers: [] })
await put('the manifest of our log, which names no config', { schemaVersion: 2 })
await put('a config with an empty digest', names(''))
await put('a config with the digest of a blob that is not there', names(sum('another')))
await put('a config that is there', names(sum(config)))
