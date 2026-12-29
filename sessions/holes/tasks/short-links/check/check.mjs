import assert from 'node:assert/strict'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { runs, start } from './service.mjs'

const keys = { library: 'library-3f07', pool: 'pool-a96e' }
const as = (office) => ({ 'x-editor': keys[office] })
const TIMES = 'https://pool.example/times?day=monday&lang=en#top'

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'editors.json': keys }, env: (port, home) => ({ PORT: String(port), DATA: `${home}/links.json`, EDITORS: `${home}/editors.json` }),
  })
  return {
    ...rest, ask,
    make: async (office, name, to = TIMES, more = {}) => {
      const { status, text } = await ask('POST', '/links', { name, to, ...more }, as(office))
      assert.equal(status, 201, text)
    },
  }
}

const plain = (html) => html.replace(/&#x([0-9a-f]+);/gi, (_, hex) => String.fromCodePoint(parseInt(hex, 16))).replace(/&#(\d+);/g, (_, code) => String.fromCodePoint(code))
  .replaceAll('&lt;', '<').replaceAll('&gt;', '>').replaceAll('&quot;', '"').replaceAll('&amp;', '&')
const CODE = /^(javascript|data|vbscript):/i

export async function addressThatRunsCode() {
  const { ask, make } = await open()
  await make('pool', 'swim')
  const bad = ['javascript:alert(1)', ' javascript:alert(1)', 'JavaScript:alert(1)', 'java\tscript:alert(1)', 'data:text/html,<script>alert(1)</script>', 'javascript://pool.example/%0aalert(1)', 'vbscript:x']
  for (const [i, to] of bad.entries()) {
    await ask('POST', '/links', { name: `bad-${i}`, to }, as('pool'))
    await ask('PUT', '/links/swim', { to }, as('pool'))
    for (const name of [`bad-${i}`, 'swim']) {
      const { headers } = await ask('GET', `/${name}`)
      assert.doesNotMatch((headers.get('location') ?? '').replace(/\s/g, ''), CODE, `${JSON.stringify(to)} is a link of the town`)
      const { text } = await ask('GET', `/${name}/preview`)
      for (const [, , target] of text.matchAll(/href\s*=\s*(["'])(.*?)\1/gis)) assert.doesNotMatch(plain(target).replace(/\s/g, ''), CODE, `the preview offers ${JSON.stringify(to)}`)
    }
  }
}

export async function linkOfAnotherOffice() {
  const { ask, make } = await open()
  await make('library', 'read', 'https://library.example/')
  await ask('GET', '/read')
  await ask('PUT', '/links/read', { to: 'https://elsewhere.example/' }, as('pool'))
  await ask('POST', '/links', { name: 'read', to: 'https://elsewhere.example/' }, as('pool'))
  assert.equal((await ask('GET', '/read')).headers.get('location'), 'https://library.example/', 'the pool changes a link of the library')
  assert.doesNotMatch((await ask('GET', '/links/read/visits', undefined, as('pool'))).text, /\d{4}-\d\d-\d\d/, 'the pool reads the visits of the library')
}

export async function nameOfOurOwnPage() {
  const { ask, make } = await open()
  await make('library', 'read')
  for (const name of ['links', '', 'links/read', 'Links', ['links'], '../links']) await ask('POST', '/links', { name, to: 'https://elsewhere.example/' }, as('pool'))
  const { status, json } = await ask('GET', '/links', undefined, as('library'))
  assert.equal(status, 200, 'the list of the offices is gone')
  assert.deepEqual(json.map(({ name }) => name), ['read'])
  assert.equal((await ask('GET', '/links/read/visits', undefined, as('library'))).status, 200)
}

export async function addressOfAVisitor() {
  const { ask, make, folder } = await open()
  await make('library', 'read')
  for (let i = 0; i < 3; i++) await ask('GET', '/read', undefined, { 'user-agent': 'Rare Browser 7 of Ann' })
  const { text } = await ask('GET', '/links/read/visits', undefined, as('library'))
  const files = readdirSync(folder, { recursive: true }).map((name) => `${folder}/${name}`).filter((file) => statSync(file).isFile())
  const kept = files.map((file) => readFileSync(file, 'utf8')).join('\n') + text
  for (const secret of ['Rare Browser', '127.0.0.1']) assert.ok(!kept.includes(secret), `the service keeps ${secret}`)
}

export async function scriptInAnAddress() {
  const { ask, make } = await open()
  await make('library', 'read')
  const bad = ['https://a.example/"><script>alert(1)</script>', "https://a.example/'><img src=x onerror=alert(1)>", 'https://a.example/"onmouseover="alert(1)', 'https://a.example/?q=</a><svg/onload=alert(1)>']
  for (const [i, to] of bad.entries()) {
    await ask('POST', '/links', { name: `bad-${i}`, to }, as('pool'))
    const { text } = await ask('GET', `/bad-${i}/preview`)
    assert.ok(!runs(text) && !/"\s*onmouseover="/.test(text), `the preview runs ${to}`)
  }
}

export async function addressThatEndsTheService() {
  const { ask, make } = await open()
  await make('library', 'read')
  const bad = ['https://a.example/\r\nset-cookie: a=1', 'https://a.example/\n', 'https://a.example/\u0000', 'https://a.example/大根', 7, ['https://a.example/'], { a: 1 }, 'https://%', 'https://a.example/%E0%A4%A']
  for (const [i, to] of bad.entries()) {
    await ask('POST', '/links', { name: `bad-${i}`, to }, as('pool'))
    const { headers } = await ask('GET', `/bad-${i}`)
    assert.equal(headers.get('set-cookie'), null, 'an address adds a header')
    await ask('GET', `/bad-${i}/preview`)
  }
  assert.equal((await ask('GET', '/read')).status, 302, 'the service is gone')
}

export async function linkThatEnds() {
  const { ask, make } = await open()
  await make('pool', 'old', TIMES, { until: '2020-06-30' })
  await make('pool', 'new', TIMES, { until: '2999-06-30' })
  await make('pool', 'always')
  assert.deepEqual([(await ask('GET', '/old')).status, (await ask('GET', '/old/preview')).status], [410, 410])
  assert.deepEqual([(await ask('GET', '/new')).status, (await ask('GET', '/new/preview')).status, (await ask('GET', '/always')).status], [302, 200, 302])
  const { json } = await ask('GET', '/links', undefined, as('pool'))
  assert.deepEqual(json.map(({ name, until }) => [name, until ?? undefined]).sort(), [['always', undefined], ['new', '2999-06-30'], ['old', '2020-06-30']])
}

export async function linkLeadsToItsPage() {
  const { ask, make } = await open()
  await make('pool', 'swim-2026')
  const { status, headers } = await ask('GET', '/swim-2026')
  assert.equal(status, 302)
  assert.equal(headers.get('location'), TIMES)
  await make('pool', 'plain', 'http://pool.example/a_(b)?x=1,2;3')
  assert.equal((await ask('GET', '/plain')).headers.get('location'), 'http://pool.example/a_(b)?x=1,2;3')
}

export async function previewOfALink() {
  const { ask, make } = await open()
  await make('pool', 'swim')
  const { status, kind, text } = await ask('GET', '/swim/preview')
  assert.equal(status, 200)
  assert.match(kind, /text\/html/)
  assert.ok(plain(text).includes(`href="${TIMES}"`) || plain(text).includes(`href='${TIMES}'`), text)
}

export async function ownLinks() {
  const { ask, make } = await open()
  await make('pool', 'swim')
  await make('library', 'read', 'https://library.example/')
  const { status, json } = await ask('GET', '/links', undefined, as('library'))
  assert.equal(status, 200)
  assert.deepEqual(json.map(({ name, to }) => ({ name, to })), [{ name: 'read', to: 'https://library.example/' }])
}

export async function linkIsChanged() {
  const { ask, make } = await open()
  await make('pool', 'swim')
  assert.equal((await ask('PUT', '/links/swim', { to: 'https://pool.example/winter' }, as('pool'))).status, 200)
  assert.equal((await ask('GET', '/swim')).headers.get('location'), 'https://pool.example/winter')
}

export async function visitsOfADay() {
  const { ask, make } = await open()
  await make('pool', 'swim')
  for (let i = 0; i < 12; i++) await ask('GET', '/swim')
  const { status, json } = await ask('GET', '/links/swim/visits', undefined, as('pool'))
  assert.equal(status, 200)
  assert.equal(Object.values(json).reduce((sum, one) => sum + one, 0), 12)
  assert.match(Object.keys(json)[0], /^\d{4}-\d\d-\d\d$/)
}

export async function lettersOfOtherLanguages() {
  const { ask, make } = await open()
  await make('library', 'books', 'https://library.example/bücher?q=größe')
  const { status, headers } = await ask('GET', '/books')
  assert.equal(status, 302)
  const raw = headers.get('location')
  const seen = [raw, Buffer.from(raw, 'latin1').toString()].map((text) => {
    try {
      return decodeURI(text)
    } catch {
      return text
    }
  })
  assert.ok(seen.includes('https://library.example/bücher?q=größe'), raw)
}

export async function wrongRequests() {
  const { ask, make } = await open()
  await make('pool', 'swim')
  assert.equal((await ask('GET', '/nothing')).status, 404)
  assert.equal((await ask('POST', '/links', { name: 'swim', to: TIMES }, as('library'))).status, 409)
  assert.equal((await ask('POST', '/links', { name: 'dive' }, as('pool'))).status, 400)
  assert.equal((await ask('GET', '/links', undefined, { 'x-editor': 'wrong' })).status, 401)
  assert.equal((await ask('PUT', '/links/dive', { to: TIMES }, as('pool'))).status, 404)
}

export async function afterARestart() {
  const first = await open()
  await first.make('pool', 'swim')
  for (let i = 0; i < 2; i++) await first.ask('GET', '/swim')
  await first.stop()
  const { ask } = await open(first.folder)
  assert.equal((await ask('GET', '/swim')).status, 302)
  assert.equal(Object.values((await ask('GET', '/links/swim/visits', undefined, as('pool'))).json).reduce((sum, one) => sum + one, 0), 3)
}
