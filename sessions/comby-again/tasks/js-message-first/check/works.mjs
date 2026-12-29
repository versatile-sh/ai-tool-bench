// Broken frames have to give the same errors as before the work: the class, the message, the code and the status.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const need = createRequire(import.meta.url)
const frames = [
  '70 00', 'c1 00', '82 7f ff ff ff ff ff ff ff ff', '00 00', '83 00', '09 00', '89 7e 00 7e', '88 01 00', '88 02 03 e7', '88 03 03 e8 ff',
  '81 01 ff', '81 80 00 00 00 00', '01 01 61 81 01 62', '80 00', '82 05 01 02 03 04 05', '8b 00', '81 01 61'
]

const told = (Receiver, options, bytes) => new Promise((done) => {
  const one = new Receiver(options)
  const heard = []
  one.on('error', (e) => {
    const status = Object.getOwnPropertySymbols(e).map((s) => [String(s), e[s]])
    done([...heard, e.constructor.name, e.message, e.code, status])
  })
  one.on('message', (data) => heard.push(data.toString()))
  one.write(Buffer.from(bytes.replaceAll(' ', ''), 'hex'), () => setImmediate(() => done(heard)))
})

const all = async (root) => {
  const Receiver = need(`${root}/lib/receiver.js`)
  const out = []
  for (const options of [{}, { isServer: true }, { maxPayload: 4 }]) {
    for (const bytes of frames) out.push(await told(Receiver, options, bytes))
  }
  return out
}
const before = await all('/inputs/source')
assert.ok(before.filter((one) => one.length > 3).length > 20, JSON.stringify(before))
assert.deepEqual(await all('/work/repo'), before)
