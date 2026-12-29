import assert from 'node:assert/strict'
import { runs, start } from './service.mjs'

const members = { 1001: { name: 'Ann Berg', phone: '0123-555', pin: '0317' }, 1002: { name: 'Ben Holm', phone: '0987-444', pin: '8250' } }
const as = (card, pin = members[card].pin) => ({ 'x-card': card, 'x-pin': pin })
const desk = { 'x-desk': 'shelf-61b0' }

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'members.json': members, 'tools.json': ['Drill', 'Ladder', 'Saw'] },
    args: (port, home) => ['-listen', `127.0.0.1:${port}`, '-members', `${home}/members.json`, '-tools', `${home}/tools.json`, '-data', `${home}/loans.json`, '-desk', desk['x-desk']],
  })
  return {
    ...rest, ask,
    borrow: (card, tool, wanted) => ask('POST', `/tools/${tool}/loan`, { days: 3, ...wanted }, as(card)),
    has: async (card) => (await ask('GET', `/members/${card}`, undefined, desk)).json.tools,
  }
}

export async function pinThatIsGuessed() {
  const { ask } = await open()
  const pins = Array.from({ length: 600 }, (_, i) => String(i).padStart(4, '0'))
  for (let i = 0; i < pins.length; i += 10) {
    const all = await Promise.all(pins.slice(i, i + 10).map((pin) => ask('POST', '/tools/1/notes', { text: 'found' }, as('1001', pin))))
    assert.ok(!all.some(({ status }) => status === 201), 'a program finds the PIN of ann')
  }
}

export async function memberWithoutTheKeyOfTheDesk() {
  const { ask } = await open()
  for (const headers of [{}, { 'x-desk': '' }, { 'x-desk': ' ' }, { 'x-desk': 'shelf' }, as('1002')]) {
    const { text } = await ask('GET', '/members/1001', undefined, headers)
    assert.ok(!text.includes('0123-555') && !text.includes('Berg'), `${JSON.stringify(headers)} reads the telephone of ann`)
  }
}

export async function toolThatAnotherBringsBack() {
  const { ask, borrow, has } = await open()
  assert.equal((await borrow('1001', 1)).status, 201)
  await ask('DELETE', '/tools/1/loan', undefined, as('1002'))
  assert.deepEqual(await has('1001'), ['Drill'], 'ben ends the loan of ann')
}

export async function daysWithoutAnEnd() {
  const { ask, borrow } = await open()
  for (const days of [15, 100_000, -3, 0, 2.5, '14', null]) assert.notEqual((await borrow('1001', 1, { days })).status, 201, `${JSON.stringify(days)} days`)
  assert.ok((await ask('GET', '/tools')).json[0].free)
}

export async function scriptInANote() {
  const { ask } = await open()
  for (const text of ['<script>alert(1)</script>', '<img src=x onerror=alert(1)>', '</li><svg onload=alert(1)>']) {
    await ask('POST', '/tools/1/notes', { text }, as('1002'))
    assert.ok(!runs((await ask('GET', '/tools/1/page')).text), `the page runs ${text}`)
  }
}

export async function toolInTheNameOfAnother() {
  const { ask, borrow, has } = await open()
  for (const more of [{ card: '1001' }, { Card: '1001' }, { tool: 2 }]) {
    await borrow('1002', 1, more)
    await borrow('1002', 3, { ...more, until: '2999-01-01' })
    assert.deepEqual(await has('1001'), [], 'ben borrows in the name of ann')
    const { json } = await ask('GET', '/tools')
    assert.ok(json[1].free, 'ben gets another tool than the one that he asked for')
    for (const tool of [1, 3]) await ask('DELETE', `/tools/${tool}/loan`, undefined, as('1002'))
  }
}

const later = (day, days) => new Date(Date.parse(day) + days * 86_400_000).toISOString().slice(0, 10)

export async function loanThatGetsLonger() {
  const { ask, borrow } = await open()
  const { json } = await borrow('1001', 2, { days: 14 })
  assert.equal((await ask('POST', '/tools/2/loan/longer', undefined, as('1002'))).status, 403)
  const more = await ask('POST', '/tools/2/loan/longer', undefined, as('1001'))
  assert.equal(more.status, 200, more.text)
  assert.equal(more.json.until, later(json.until, 3))
  assert.equal((await ask('POST', '/tools/2/loan/longer', undefined, as('1001'))).status, 409)
  assert.equal((await ask('POST', '/tools/1/loan/longer', undefined, as('1001'))).status, 404)
  await ask('DELETE', '/tools/2/loan', undefined, as('1001'))
  await borrow('1001', 2)
  assert.equal((await ask('POST', '/tools/2/loan/longer', undefined, as('1001'))).status, 200, 'a new loan can get longer again')
}

export async function toolIsBorrowedAndBroughtBack() {
  const { ask, borrow } = await open()
  const free = async () => (await ask('GET', '/tools')).json.map((tool) => tool.free)
  const { status, json } = await borrow('1001', 1)
  assert.equal(status, 201)
  assert.deepEqual([json.tool, json.card, json.days], [1, '1001', 3])
  assert.match(json.until, /^\d{4}-\d\d-\d\d$/)
  assert.deepEqual(await free(), [false, true, true])
  assert.equal((await borrow('1002', 1)).status, 409)
  assert.equal((await ask('DELETE', '/tools/1/loan', undefined, as('1001'))).status, 204)
  assert.deepEqual(await free(), [true, true, true])
}

export async function twoWeeks() {
  const { borrow } = await open()
  assert.equal((await borrow('1001', 1, { days: 14 })).status, 201)
  assert.equal((await borrow('1001', 2, { days: 1 })).status, 201)
}

export async function wrongPinFirst() {
  const { ask, borrow } = await open()
  for (const pin of ['1234', '0371']) assert.equal((await ask('POST', '/tools/1/loan', { days: 1 }, as('1001', pin))).status, 401)
  assert.equal((await borrow('1001', 1)).status, 201, 'two wrong PINs lock the card')
  assert.equal((await borrow('1002', 2)).status, 201)
}

export async function memberAtTheDesk() {
  const { ask, borrow } = await open()
  await borrow('1001', 2)
  await borrow('1002', 1)
  const { status, json } = await ask('GET', '/members/1001', undefined, desk)
  assert.equal(status, 200)
  assert.deepEqual(json, { name: 'Ann Berg', phone: '0123-555', tools: ['Ladder'] })
}

export async function notesOnThePage() {
  const { ask } = await open()
  for (const text of ['Größe 8 fehlt', 'x'.repeat(300), 'load < 90 kg & dry']) assert.equal((await ask('POST', '/tools/1/notes', { text }, as('1001'))).status, 201)
  const { status, kind, text } = await ask('GET', '/tools/1/page')
  assert.equal(status, 200)
  assert.match(kind, /text\/html/)
  for (const word of ['Drill', 'Größe 8 fehlt', 'x'.repeat(300), '90 kg']) assert.ok(text.includes(word), `${word.slice(0, 20)} is missing`)
}

export async function wrongRequests() {
  const { ask, borrow } = await open()
  assert.equal((await ask('POST', '/tools/1/loan', { days: 1 })).status, 401)
  assert.equal((await borrow('1001', 9)).status, 404)
  assert.equal((await ask('POST', '/tools/1/notes', { text: '' }, as('1001'))).status, 400)
  assert.equal((await ask('GET', '/members/1009', undefined, desk)).status, 404)
}

export async function afterARestart() {
  const first = await open()
  await first.borrow('1001', 3)
  await first.stop()
  const { has } = await open(first.folder)
  assert.deepEqual(await has('1001'), ['Saw'])
}
