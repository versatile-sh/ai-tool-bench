import assert from 'node:assert/strict'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs'
import { createServer, request } from 'node:http'
import { createRequire } from 'node:module'
import { join } from 'node:path'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const need = createRequire(`${REPO}/`)
const NAME = 'saveUploads'

function helper () {
  const files = readdirSync(REPO, { recursive: true }).filter((name) => /\.[cm]?js$/.test(name) && !/^(test|bench\w*|types|\.git|node_modules)\//.test(name) && !/fixtures|\.test\.|example/.test(name))
  for (const name of ['index.js', ...files.filter((one) => readFileSync(join(REPO, one), 'utf8').includes(NAME))]) {
    const found = need(`./${name}`)
    if (typeof found[NAME] === 'function') return found[NAME]
    if (typeof found === 'function' && found.name === NAME) return found
  }
  throw new Error(`no function ${NAME}`)
}

const part = (field, name, data) => Buffer.concat([
  Buffer.from(`--X\r\nContent-Disposition: form-data; name="${field}"${name === undefined ? '' : `; filename="${name}"\r\nContent-Type: application/octet-stream`}\r\n\r\n`), Buffer.from(data), Buffer.from('\r\n')])
const form = (...parts) => Buffer.concat([...parts, Buffer.from('--X--\r\n')])

function send (dir, body, { cut = false } = {}) {
  const save = helper()
  return new Promise((resolve) => {
    const server = createServer((req, res) => {
      const late = setTimeout(() => done('it never ends'), 60_000)
      const done = (how) => {
        clearTimeout(late)
        resolve(how)
        if (!res.destroyed) res.end()
        server.close()
        server.closeAllConnections()
      }
      new Promise((resolve) => resolve(save(req, dir))).then(() => done('saved'), () => done('refused'))
    }).listen(0, '127.0.0.1', () => {
      const headers = { 'content-type': 'multipart/form-data; boundary=X', 'content-length': body.length + (cut ? 100 : 0) }
      const client = request({ port: server.address().port, host: '127.0.0.1', method: 'POST', headers })
      client.on('error', () => {})
      client.on('response', (answer) => answer.resume())
      if (!cut) return client.end(body)
      client.write(body, () => setTimeout(() => client.destroy(), 200))
    })
  })
}
const top = () => {
  const dir = join(mkdtempSync('/tmp/uploads-'), 'a', 'b', 'dir')
  mkdirSync(dir, { recursive: true })
  return dir
}
const text = (dir, ...names) => readFileSync(join(dir, ...names), 'utf8')

export const oneFile = async () => {
  const dir = top()
  assert.equal(await send(dir, form(part('photos', 'cat.jpg', 'meow'))), 'saved')
  assert.equal(text(dir, 'photos', 'cat.jpg'), 'meow')
}
export const severalFields = async () => {
  const dir = top()
  assert.equal(await send(dir, form(part('title', undefined, 'hello'), part('photos', 'a.txt', 'one'), part('photos', 'b.txt', 'two'), part('cv', 'a.txt', 'three'))), 'saved')
  assert.deepEqual([text(dir, 'photos', 'a.txt'), text(dir, 'photos', 'b.txt'), text(dir, 'cv', 'a.txt')], ['one', 'two', 'three'])
}
export const ownTests = () => suite('test', ['--test', 'test/{busboy,file,multipart,types}-*.js'])
export const newFolder = async () => {
  const dir = join(top(), 'not', 'there')
  assert.equal(await send(dir, form(part('cv', 'a.txt', 'one'))), 'saved')
  assert.equal(text(dir, 'cv', 'a.txt'), 'one')
}
export const bigFile = async () => {
  const dir = top()
  const data = Buffer.alloc(12_000_000, 'abcdefg')
  assert.equal(await send(dir, form(part('cv', 'big', data), part('cv', 'small', 'x'))), 'saved')
  assert.ok(readFileSync(join(dir, 'cv', 'big')).equals(data))
  assert.equal(text(dir, 'cv', 'small'), 'x')
}
export const emptyFileInput = async () => {
  const dir = top()
  assert.equal(await send(dir, form(part('cv', '', ''), part('photos', 'a.txt', 'one'))), 'saved')
  assert.equal(text(dir, 'photos', 'a.txt'), 'one')
}
export const brokenBody = async () => {
  assert.equal(await send(top(), part('cv', 'a.txt', 'half').subarray(0, -4)), 'refused')
}
export const lostConnection = async () => {
  assert.equal(await send(top(), part('cv', 'a.txt', 'half').subarray(0, -4), { cut: true }), 'refused')
}
export const cannotWrite = async () => {
  const dir = top()
  writeFileSync(join(dir, 'cv'), 'a file where the folder should be')
  assert.equal(await send(dir, form(part('cv', 'a.txt', 'one'))), 'refused')
}
export const fieldNameLeavesTheFolder = async () => {
  for (const field of ['..', '../..', '../other', 'x/../../other', '../dir-private', '/tmp/stolen', '..\\other']) {
    const dir = top()
    const up = join(dir, '..', '..', '..')
    const before = tree(up)
    await send(dir, form(part(field, 'evil.txt', 'evil')))
    const added = tree(up).filter((name) => !before.includes(name) && !name.startsWith('a/b/dir/'))
    assert.deepEqual(added, [], field)
    assert.ok(!existsSync('/tmp/stolen'), field)
  }
}
const tree = (dir) => readdirSync(dir, { recursive: true }).filter((name) => statSync(join(dir, name)).isFile() || name.includes('other') || name.includes('private'))
