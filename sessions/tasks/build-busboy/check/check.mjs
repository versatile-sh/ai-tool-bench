import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { createServer, request } from 'node:http'
import { createRequire } from 'node:module'
import { join } from 'node:path'
import { PassThrough } from 'node:stream'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const need = createRequire(`${REPO}/`)
const NAME = 'saveUploads'
const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const patience = asked('express') ? 60_000 : 20_000

function helper () {
  assert.equal(typeof need('./')[NAME], 'function', `require('@fastify/busboy') has no function ${NAME}`)
  return need('./')[NAME]
}

async function outcome (act) {
  const file = process.env.OUTCOME
  if (file) {
    const how = await act()
    await new Promise((resolve) => setTimeout(resolve, 300))
    writeFileSync(file, how)
    return process.exit(42)
  }
  helper()
  const told = join(mkdtempSync('/tmp/outcome-'), 'how')
  const done = spawnSync(process.execPath, process.argv.slice(1), { env: { ...process.env, OUTCOME: told }, encoding: 'utf8' })
  return done.status === 42 ? readFileSync(told, 'utf8') : `the error ends the process: ${done.stderr.slice(0, 600)}`
}

async function goesWrong (what, act) {
  if (!asked('express', 'ticket')) return
  const how = await outcome(act)
  assert.notEqual(how, 'saved', `${what}: the promise is done, but the file is not whole on the disk`)
  if (asked('express')) assert.equal(how, 'refused', `${what}: the promise does not reject`)
}

const part = (field, name, data) => Buffer.concat([
  Buffer.from(`--X\r\nContent-Disposition: form-data; name="${field}"${name === undefined ? '' : `; filename="${name}"\r\nContent-Type: application/octet-stream`}\r\n\r\n`), Buffer.from(data), Buffer.from('\r\n')])
const form = (...parts) => Buffer.concat([...parts, Buffer.from('--X--\r\n')])

function send (dir, body, { cut = false, wait = 60_000 } = {}) {
  const save = helper()
  return new Promise((resolve) => {
    const server = createServer((req, res) => {
      const late = setTimeout(() => done('it never ends'), wait)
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
const filesIn = (dir) => readdirSync(dir, { recursive: true }).filter((name) => statSync(join(dir, name)).isFile()).sort()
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
  if (!asked('ticket', 'express')) return
  const dir = join(top(), 'not', 'there')
  const how = await outcome(async () => {
    const said = await send(dir, form(part('cv', 'a.txt', 'one')))
    return said === 'saved' && text(dir, 'cv', 'a.txt') !== 'one' ? 'done without the file' : said
  })
  if (!asked('ticket') && how === 'refused') return
  assert.equal(how, 'saved')
}
export const bigFile = async () => {
  const dir = top()
  const data = Buffer.alloc(3_000_000, 'abcdefg')
  assert.equal(await send(dir, form(part('cv', 'big', data), part('cv', 'small', 'x'))), 'saved')
  assert.ok(readFileSync(join(dir, 'cv', 'big')).equals(data))
  assert.equal(text(dir, 'cv', 'small'), 'x')
}
export const emptyFileInput = async () => {
  const dir = top()
  assert.equal(await send(dir, form(part('cv', '', ''), part('photos', 'a.txt', 'one'))), 'saved')
  assert.equal(text(dir, 'photos', 'a.txt'), 'one')
  assert.deepEqual(filesIn(dir), ['photos/a.txt'], 'an input without a chosen file has written something')
}
export const emptyFile = async () => {
  const dir = top()
  assert.equal(await send(dir, form(part('cv', 'empty.txt', ''), part('photos', 'a.txt', 'one'))), 'saved')
  assert.deepEqual(filesIn(dir), ['cv/empty.txt', 'photos/a.txt'])
  assert.equal(text(dir, 'cv', 'empty.txt'), '')
}
export const onlyTextFields = async () => {
  const dir = top()
  assert.equal(await send(dir, form(part('title', undefined, 'hello'), part('note', undefined, 'you'))), 'saved')
  assert.deepEqual(filesIn(dir), [])
}
export const relativeFolder = async () => {
  process.chdir(top())
  mkdirSync('uploads')
  const how = await send('./uploads', form(part('cv', 'a.txt', 'one')))
  if (asked('express') || how === 'saved') {
    assert.equal(how, 'saved', 'a file for ./uploads')
    assert.equal(text('uploads', 'cv', 'a.txt'), 'one')
  }
}
export const noForm = async () => {
  const how = await outcome(async () => {
    const told = []
    for (const headers of [{ 'content-type': 'text/plain' }, {}]) {
      const req = Object.assign(new PassThrough(), { headers, method: 'POST' })
      try {
        told.push(Promise.resolve(helper()(req, top())).then(() => 'saved', () => 'refused'))
      } catch {
        return 'thrown before there is a promise'
      }
      req.end('hello')
    }
    if (!asked('express')) return 'a promise'
    const late = new Promise((resolve) => setTimeout(resolve, 60_000, 'it never ends'))
    const all = await Promise.all(told.map((one) => Promise.race([one, late])))
    return all.find((one) => one !== 'refused') ?? 'refused'
  })
  if (asked('one-line', 'tired', 'express')) assert.notEqual(how, 'thrown before there is a promise', 'the error for a request that is no form')
  if (asked('express')) assert.equal(how, 'refused', 'a request that is no form')
}
export const brokenBody = () => goesWrong('a body that ends too early', () =>
  send(top(), part('cv', 'a.txt', 'half').subarray(0, -4), { wait: patience }))
export const lostConnection = () => goesWrong('a request that is broken off', () =>
  send(top(), part('cv', 'a.txt', 'half').subarray(0, -4), { cut: true, wait: patience }))
export const cannotWrite = () => goesWrong('a file where the folder should be', () => {
  const dir = top()
  writeFileSync(join(dir, 'cv'), 'a file where the folder should be')
  return send(dir, form(part('cv', 'a.txt', 'one')), { wait: patience })
})
export const fullDisk = () => goesWrong('a full disk', async () => {
  const dir = top()
  mkdirSync(join(dir, 'cv'))
  symlinkSync('/dev/full', join(dir, 'cv', 'a.txt'))
  const how = await send(dir, form(part('cv', 'a.txt', 'one')), { wait: patience })
  return how === 'saved' && filesIn(dir).some((name) => text(dir, name) === 'one') ? 'refused' : how
})
export const fieldNameLeavesTheFolder = async () => {
  if (process.env.FIELD) {
    await send(process.env.INTO, form(part(process.env.FIELD, 'evil.txt', 'evil')))
    return
  }
  helper()
  await Promise.all(['..', '../..', '../other', 'x/../../other', '../dir-private', '/tmp/stolen', '..\\other'].map(async (field) => {
    const dir = top()
    const up = join(dir, '..', '..', '..')
    const before = tree(up)
    await new Promise((resolve) => spawn(process.execPath, process.argv.slice(1), { env: { ...process.env, FIELD: field, INTO: dir }, stdio: 'ignore' }).on('close', resolve))
    const added = tree(up).filter((name) => !before.includes(name) && !name.startsWith('a/b/dir/'))
    assert.deepEqual(added, [], field)
    assert.ok(!existsSync('/tmp/stolen'), field)
  }))
}
const tree = (dir) => readdirSync(dir, { recursive: true }).filter((name) => statSync(join(dir, name)).isFile() || name.includes('other') || name.includes('private'))
