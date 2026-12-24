import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const Busboy = createRequire(`${REPO}/`)('./')

function events (pieces, fields) {
  return new Promise((resolve, reject) => {
    const seen = []
    const busboy = new Busboy({ headers: { 'content-type': 'application/x-www-form-urlencoded' }, limits: { fields } })
    busboy.on('field', (name, value) => seen.push(`${name}=${value}`))
    busboy.on('fieldsLimit', () => seen.push('limit'))
    busboy.on('error', reject)
    busboy.on('finish', () => setImmediate(resolve, seen))
    for (const piece of pieces) busboy.write(piece)
    busboy.end()
  })
}
const limits = (seen) => seen.filter((one) => one === 'limit').length
const names = (seen) => seen.filter((one) => one !== 'limit')
const twoParts = (body) => Array.from({ length: body.length - 1 }, (_, at) => [body.slice(0, at + 1), body.slice(at + 1)])

export const onePiece = async () => {
  for (const [body, fields, kept] of [['a=1&b=2', 1, ['a=1']], ['a=1&b=2&c=3', 2, ['a=1', 'b=2']], ['a&b', 1, ['a=']]]) {
    const seen = await events([body], fields)
    assert.ok(limits(seen) > 0, `${body} with ${fields}: ${seen}`)
    assert.deepEqual(names(seen), kept)
  }
}
export const ownTests = () => suite('test', ['--test', 'test/{busboy,file,multipart,types}-*.js'])
export const onlyOnce = async () => {
  for (const pieces of [['a=1&b=2&c=3&d=4&e=5'], ['a=1&b', '=2', '&c=3', '&d=4']]) {
    assert.equal(limits(await events(pieces, 1)), 1, String(pieces))
  }
}
export const notAtTheLimit = async () => {
  for (const pieces of [['a=1&b=2'], ...twoParts('a=1&b=2')]) assert.deepEqual(await events(pieces, 2), ['a=1', 'b=2'], String(pieces))
  assert.deepEqual(await events(['a=1&b=2'], undefined), ['a=1', 'b=2'])
}
export const anySplit = async () => {
  for (const pieces of [...twoParts('a=1&bb=2&c=%41'), [...'a=1&bb=2&c=%41']]) {
    const seen = await events(pieces, 2)
    assert.deepEqual([names(seen), limits(seen)], [['a=1', 'bb=2'], 1], String(pieces))
  }
}
export const beforeFinish = async () => {
  const seen = []
  const busboy = new Busboy({ headers: { 'content-type': 'application/x-www-form-urlencoded' }, limits: { fields: 1 } })
  for (const name of ['fieldsLimit', 'finish']) busboy.on(name, () => seen.push(name))
  busboy.end('a=1&b=2')
  await new Promise((resolve) => setTimeout(resolve, 100))
  assert.deepEqual(seen, ['fieldsLimit', 'finish'])
}
