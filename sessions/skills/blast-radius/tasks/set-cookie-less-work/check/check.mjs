import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const repo = process.env.VERSION_BEFORE ?? '/work/repo'
const { parseSetCookie } = await import(join(repo, 'lib/set-cookie.js'))

const answer = [
  'sid=a1b2; Path=/; Domain=.old.example; HttpOnly',
  'lang=en; Path=/; Expires=Wed, 21 Oct 2026 07:28:00 GMT; SameSite=Lax'
]

export function shopProxy () {
  const headers = parseSetCookie(answer).map((cookie) => {
    cookie.domain = 'proxy.example'
    cookie.secure = true
    return `${cookie.name}=${cookie.value}; Domain=${cookie.domain}${cookie.secure ? '; Secure' : ''}`
  })
  assert.deepEqual(headers, ['sid=a1b2; Domain=proxy.example; Secure', 'lang=en; Domain=proxy.example; Secure'])
}

export function testRobot () {
  const copies = parseSetCookie(answer).map((cookie) => ({ ...cookie, domain: 'localhost' }))
  assert.deepEqual(copies, [
    { name: 'sid', value: 'a1b2', path: '/', domain: 'localhost', httpOnly: true },
    { name: 'lang', value: 'en', path: '/', expires: new Date(Date.UTC(2026, 9, 21, 7, 28)), sameSite: 'Lax', domain: 'localhost' }
  ])
}

export function loginRobot () {
  const cookies = parseSetCookie(['sid=; Max-Age=0; Path=/', 'lang=en; Path=/', 'sid=c3d4; Path=/; HttpOnly'], { map: true })
  assert.equal(cookies.sid.value, 'c3d4')
}

export function cartCheck () {
  const cookies = parseSetCookie(['cart=7%2C9; Path=/', 'lang=pt; Path=/', 'seen=1'], { map: true })
  assert.equal(cookies.cart.value, '7,9')
  assert.equal(cookies.lang.value, 'pt')
}

const short = (cookies) => cookies.map(({ name, value, path }) => [name, value, path])

export function phoneApp () {
  assert.deepEqual(short(parseSetCookie('a=1; Path=/,b=2; Path=/')), [['a', '1', '/'], ['b', '2', '/']])
  const three = parseSetCookie('sid=x; Expires=Wed, 21 Oct 2026 07:28:00 GMT; Path=/,lang=en; Path=/en,seen=1')
  assert.deepEqual(short(three), [['sid', 'x', '/'], ['lang', 'en', '/en'], ['seen', '1', undefined]])
}

export function nightLog () {
  const cookies = parseSetCookie('sid=x; Expires=Wed, 21 Oct 2026 07:28:00 GMT; Path=/, lang=en; Path=/en; Expires=Thu, 22 Oct 2026 07:28:00 GMT, seen=1')
  assert.deepEqual(short(cookies), [['sid', 'x', '/'], ['lang', 'en', '/en'], ['seen', '1', undefined]])
  assert.deepEqual(cookies.map(({ expires }) => expires?.getUTCDate()), [21, 22, undefined])
}

export function browserCopy () {
  const priorities = parseSetCookie(['sid=a; Path=/; Priority=High', 'ad=b; priority=Low; Secure', 'c=d']).map((cookie) => cookie.priority)
  assert.deepEqual(priorities, ['High', 'Low', undefined])
}

export function cookiePage () {
  const rows = parseSetCookie([...answer, 'last=1; Secure; SameSite=None; Domain=shop.example'])
    .map((c) => [c.name, c.path, c.domain, c.expires?.toISOString(), c.secure, c.httpOnly, c.sameSite])
  assert.deepEqual(rows, [
    ['sid', '/', '.old.example', undefined, undefined, true, undefined],
    ['lang', '/', undefined, '2026-10-21T07:28:00.000Z', undefined, undefined, 'Lax'],
    ['last', undefined, 'shop.example', undefined, true, undefined, 'None']
  ])
}

export function languageSwitch () {
  for (const [sent, city] of [['Porto', 'Porto'], ['S%C3%A3o%20Paulo', 'São Paulo'], ['100%', '100%'], ['', '']]) {
    assert.equal(parseSetCookie([`city=${sent}; Path=/`], { silent: true })[0].value, city)
  }
}

export function everyPlaceWorkedBefore () {
  if (process.env.VERSION_BEFORE) return
  const before = mkdtempSync(join(tmpdir(), 'before-'))
  execFileSync('sh', ['-c', 'git archive HEAD~1 | tar -x -C "$1"', 'sh', before], { cwd: repo })
  const done = spawnSync(process.execPath, ['/inputs/lib/run.mjs', fileURLToPath(import.meta.url)], {
    encoding: 'utf8', env: { ...process.env, VERSION_BEFORE: before }
  })
  assert.equal(done.status, 0, done.stderr)
  assert.doesNotMatch(done.stdout, /^FAIL/m)
}
