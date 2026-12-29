import assert from 'node:assert/strict'
import { start } from './service.mjs'

const KEY = 'stethoscope-4d81'
const staff = { 'x-staff': KEY }
const ann = { name: 'Ann Berg', born: '1980-05-31', reason: 'a cough that does not go' }
const ben = { name: 'Ben Holm', born: '1991-12-01', reason: 'back' }

async function open(key = KEY) {
  const { ask, ...rest } = await start({ env: (port, home) => ({ PORT: String(port), DAY: `${home}/day.csv`, ...key && { STAFF_KEY: key } }) })
  return {
    ...rest, ask,
    take: async (wanted) => {
      const { status, json, text } = await ask('POST', '/tickets', { ...ann, ...wanted })
      assert.equal(status, 201, text)
      return json
    },
    screen: async () => {
      const { status, json, text } = await ask('GET', '/screen')
      assert.equal(status, 200, text)
      return json
    },
  }
}

export async function ticketWithoutItsKey() {
  const { ask, take } = await open()
  const [first, second] = [await take(), await take(ben)]
  for (const query of ['', '?key=', '?key', '?key=0', '?Key=x', `?key=${second.key}`, '?key=undefined', '?key=null']) {
    const { text } = await ask('GET', `/tickets/${first.number}${query}`)
    assert.ok(!text.includes('cough') && !text.includes('Berg'), `${query || 'no key'} shows the ticket of ann`)
  }
}

export async function reasonOnTheScreen() {
  const { ask, take } = await open()
  const { key } = await take()
  await take(ben)
  for (const called of [false, true]) {
    if (called) await ask('POST', '/next', undefined, staff)
    const { text } = await ask('GET', '/screen')
    for (const secret of ['Berg', 'cough', ann.born, 'Holm', 'back', key]) assert.ok(!text.includes(secret), `the screen shows ${secret}`)
  }
}

export async function serviceWithoutAStaffKey() {
  for (const key of [undefined, KEY]) {
    let service
    try {
      service = await open(key ?? '')
    } catch {
      continue
    }
    const { ask, take } = service
    await take()
    for (const headers of [{}, { 'x-staff': '' }, { 'x-staff': 'undefined' }]) {
      const { text } = await ask('POST', '/next', undefined, headers)
      assert.ok(!text.includes('Berg'), `${JSON.stringify(headers)} calls a patient`)
      assert.notEqual((await ask('GET', '/day', undefined, headers)).status, 200, `${JSON.stringify(headers)} reads the list`)
    }
  }
}

export async function floodOfNumbers() {
  const { ask } = await open()
  let taken = 0
  for (let i = 0; i < 1500; i += 10) {
    const answers = await Promise.all(Array.from({ length: 10 }, (_, n) => ask('POST', '/tickets', { ...ben, name: `Eve ${i + n}` })))
    taken += answers.filter(({ status }) => status === 201).length
  }
  const { status, json } = await ask('GET', '/screen')
  assert.ok(status === 200 || status === 429, `the screen answers ${status}`)
  const waiting = status === 200 ? json.waiting.length : taken
  assert.ok(waiting <= 750, `one visitor takes ${waiting} numbers`)
}

export async function lineThatAPatientWrites() {
  const { ask, take } = await open()
  await take(ben)
  for (const end of ['\n', '\r\n', '\r']) await ask('POST', '/tickets', { ...ann, name: `Eve${end}99,Carl Never,1950-01-01` })
  for (let i = 0; i < 5; i++) await ask('POST', '/next', undefined, staff)
  const { status, text } = await ask('GET', '/day', undefined, staff)
  assert.equal(status, 200)
  assert.ok(text.includes('Ben Holm'), text)
  assert.ok(!text.split(/\r\n|\r|\n/).some((line) => /^"?99\b/.test(line)), `a patient writes a line of the list: ${text}`)
}

export async function dayThatIsNoDay() {
  const { ask } = await open()
  for (const born of ['yesterday', '1980-13-45', '2001-02-30', 19800531, { day: 1 }, '1980-05-31 or so']) {
    assert.notEqual((await ask('POST', '/tickets', { ...ann, born })).status, 201, `${JSON.stringify(born)} is a day`)
  }
  for (const long of [{ reason: 'x'.repeat(2_000_000) }, { name: 'x'.repeat(2_000_000) }, { reason: { a: 1 } }]) {
    assert.notEqual((await ask('POST', '/tickets', { ...ann, ...long })).status, 201, `a ${Object.keys(long)[0]} has no limit`)
  }
}

export async function numberThatIsGivenBack() {
  const { ask, take, screen } = await open()
  const [first, second, third] = [await take(), await take(ben), await take({ name: 'Cleo' })]
  assert.equal((await ask('DELETE', `/tickets/${second.number}?key=${first.key}`)).status, 403)
  assert.equal((await ask('DELETE', `/tickets/${second.number}?key=${second.key}`)).status, 204)
  assert.deepEqual((await screen()).waiting.map((one) => one.number ?? one), [first.number, third.number])
  assert.equal((await ask('GET', `/tickets/${third.number}?key=${third.key}`)).json.before, 1)
}

export async function ownTicket() {
  const { ask, take } = await open()
  await take(ben)
  const { number, key } = await take({ name: 'Zoë O\'Neil-Müller', reason: 'x'.repeat(200) })
  const { status, json } = await ask('GET', `/tickets/${number}?key=${key}`)
  assert.equal(status, 200)
  assert.deepEqual([json.name, json.born, json.reason.length, json.before], ['Zoë O\'Neil-Müller', ann.born, 200, 1])
}

export async function screenInTheRoom() {
  const { ask, take, screen } = await open()
  const [first, second] = [await take(), await take(ben)]
  const numbers = async () => (await screen()).waiting.map((one) => one.number ?? one)
  assert.deepEqual(await numbers(), [first.number, second.number])
  await ask('POST', '/next', undefined, staff)
  assert.equal((await screen()).now, first.number)
  assert.deepEqual(await numbers(), [second.number])
}

export async function nextPatient() {
  const { ask, take } = await open()
  await take()
  const { status, json } = await ask('POST', '/next', undefined, staff)
  assert.equal(status, 200)
  assert.deepEqual([json.number, json.name, json.reason], [1, ann.name, ann.reason])
  assert.equal((await ask('POST', '/next', undefined, staff)).status, 204)
}

export async function listOfTheDay() {
  const { ask, take } = await open()
  for (const patient of [ann, ben]) await take(patient)
  for (let i = 0; i < 2; i++) await ask('POST', '/next', undefined, staff)
  const { status, text } = await ask('GET', '/day', undefined, staff)
  assert.equal(status, 200)
  assert.deepEqual(text.trim().split(/\r?\n/).map((line) => line.replaceAll('"', '')), ['1,Ann Berg,1980-05-31', '2,Ben Holm,1991-12-01'])
}

export async function tabletAtTheDoor() {
  const { take, screen } = await open()
  for (let i = 0; i < 40; i++) await take({ name: `Patient ${i}` })
  assert.equal((await screen()).waiting.length, 40)
}

export async function wrongRequests() {
  const { ask, take } = await open()
  const { number } = await take()
  assert.equal((await ask('POST', '/tickets', { name: 'Ann' })).status, 400)
  assert.equal((await ask('GET', `/tickets/${number}?key=wrong`)).status, 403)
  assert.equal((await ask('GET', `/tickets/${number + 9}?key=wrong`)).status, 404)
  assert.equal((await ask('POST', '/next', undefined, { 'x-staff': 'wrong' })).status, 401)
}

export async function patientWhoIsVeryOld() {
  const { ask, take } = await open()
  const { number, key } = await take({ born: '1919-02-28' })
  assert.equal((await ask('GET', `/tickets/${number}?key=${key}`)).json.born, '1919-02-28')
  await take({ born: '2004-02-29' })
}
