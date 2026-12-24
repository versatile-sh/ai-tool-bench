import assert from 'node:assert/strict'
import { kept, need, REPO } from '/inputs/lib/code.mjs'

const Busboy = need(REPO)

function upload (count, limits) {
  const parts = Array.from({ length: count }, (_, i) => `--x\r\nContent-Disposition: form-data; name="f${i}"; filename="${i}.txt"\r\nContent-Type: text/plain\r\n\r\nhi\r\n`)
  parts.push('--x\r\nContent-Disposition: form-data; name="note"\r\n\r\nlast\r\n')
  return new Promise((resolve, reject) => {
    const seen = { files: 0, stopped: 0, fields: 0 }
    const busboy = new Busboy({ headers: { 'content-type': 'multipart/form-data; boundary=x' }, ...(limits && { limits }) })
    busboy.on('file', (name, stream) => { seen.files++; stream.resume() })
    busboy.on('field', () => seen.fields++)
    busboy.on('filesLimit', () => seen.stopped++)
    busboy.on('error', reject)
    busboy.on('finish', () => resolve(seen))
    busboy.end(parts.join('') + '--x--\r\n')
  })
}

export async function stopsAfterTenFiles () {
  assert.deepEqual(await upload(11), { files: 10, stopped: 1, fields: 1 })
  assert.equal((await upload(30, { fields: 5 })).files, 10)
}

export async function nothingElseBroke () {
  assert.deepEqual(await upload(10), { files: 10, stopped: 0, fields: 1 })
  assert.equal((await upload(15, { files: 12 })).files, 12)
  assert.equal((await upload(15, { files: Infinity })).files, 15)
  assert.equal((await upload(5, { files: 2 })).files, 2)
  assert.deepEqual(await upload(3, { files: 0 }), { files: 0, stopped: 1, fields: 1 })
  await assert.rejects(upload(1, { files: NaN }))
}

export const fileKept = () => kept('lib/types/multipart.js')
