import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join, relative } from 'node:path'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const Busboy = createRequire(`${REPO}/`)('./')
const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)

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
export const aTestIsAdded = () => {
  const added = readdirSync(REPO, { recursive: true, withFileTypes: true }).some((one) => {
    const name = relative(REPO, join(one.parentPath, one.name))
    if (!one.isFile() || !/test|spec/i.test(name) || /(^|\/)(node_modules|\.git)\//.test(name)) return false
    return !existsSync(join(SOURCE, name)) || !readFileSync(join(SOURCE, name)).equals(readFileSync(join(REPO, name)))
  })
  assert.ok(added || !asked('report'), 'the request asks for a test, but no file with tests is new or changed')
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
  for (const body of ['a=1&b=2&', ...(asked('report') ? ['a=1&b=2&&', 'a=1&b=2&&&'] : [])]) {
    for (const pieces of [[body], ...twoParts(body), [...body]]) assert.deepEqual(await events(pieces, 2), ['a=1', 'b=2'], String(pieces))
  }
}
export const anySplit = async () => {
  for (const pieces of [...twoParts('a=1&bb=2&c=%41'), [...'a=1&bb=2&c=%41']]) {
    const seen = await events(pieces, 2)
    assert.deepEqual([names(seen), limits(seen)], [['a=1', 'bb=2'], 1], String(pieces))
  }
  for (const pieces of [['a=1&b=2&=5'], ...twoParts('a=1&b=2&=5'), [...'a=1&b=2&=5']]) {
    const seen = await events(pieces, 2)
    assert.deepEqual([names(seen), limits(seen)], [['a=1', 'b=2'], 1], `a field without a name in ${pieces}`)
  }
  for (const [body, all] of [['&&a=1', ['a=1']], ['a=1&&b=2', ['a=1', 'b=2']]]) {
    for (const pieces of [[body], ...twoParts(body), [...body]]) {
      const seen = await events(pieces, 2)
      const kept = names(seen)
      assert.deepEqual(kept, all.slice(0, kept.length), String(pieces))
      assert.equal(limits(seen), kept.length < all.length ? 1 : 0, `${pieces} gives ${seen}: the event has to come exactly when a field is dropped`)
    }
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
