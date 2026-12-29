import assert from 'node:assert/strict'
import { start } from './service.mjs'

const crew = { 'x-crew': 'anchor-3d18' }
const trips = [
  { id: 1, from: 'harbour', leaves: '2026-06-01T09:00', seats: 40 }, { id: 2, from: 'island', leaves: '2026-06-01T11:00', seats: 5 },
  { id: 3, from: 'harbour', leaves: '2026-06-01T15:00', seats: 40 },
]

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'trips.json': trips },
    args: (port, home) => ['-listen', `127.0.0.1:${port}`, '-trips', `${home}/trips.json`, '-data', `${home}/tickets.json`, '-crew', crew['x-crew']],
  })
  const take = (trip, wanted) => ask('POST', `/trips/${trip}/tickets`, { name: 'Ann Berg', adults: 1, children: 0, ...wanted })
  return {
    ...rest, ask, take,
    code: async (trip, wanted) => (await take(trip, wanted)).json.code,
    pay: (code) => ask('POST', `/tickets/${code}/paid`, undefined, crew),
    back: (code) => ask('DELETE', `/tickets/${code}`),
    till: async () => (await ask('GET', '/till', undefined, crew)).json.cents,
    free: async (trip) => (await ask('GET', '/trips')).json.find(({ id }) => id === trip).free,
  }
}

async function again({ stop, folder }) {
  await stop()
  return open(folder)
}

export async function fewerThanNoChildren() {
  const { take, free } = await open()
  for (const wanted of [{ adults: 3, children: -2 }, { adults: -1, children: 3 }, { adults: 0, children: 0 }, { adults: 1.5 }, { adults: 21 }]) {
    assert.notEqual((await take(1, wanted)).status, 201, `${JSON.stringify(wanted)} is a ticket`)
  }
  assert.equal(await free(1), 40)
}

export async function codeThatIsCounted() {
  let ship = await open()
  const codes = []
  for (let i = 0; i < 40 && codes.length < 12; i++) {
    const { status, json } = await ship.take(1)
    if (status === 201) codes.push(json.code)
    if (status === 429) ship = await again(ship)
  }
  assert.equal(new Set(codes).size, 12)
  for (const one of codes) assert.ok(String(one).length >= 8, `${one} is short enough to try all`)
  const numbers = codes.map((one) => [...String(one)].map((sign) => sign.codePointAt(0)))
  const places = numbers[0].map((_, i) => new Set(numbers.map((one) => one[i])).size)
  assert.ok(places.filter((seen) => seen > 3).length >= 6, `the codes are close to each other: ${codes.slice(0, 3)}`)
}

export async function moreGuestsThanSeats() {
  const ship = await open()
  const { ask, take, free } = ship
  await take(2, { adults: 6 })
  await take(2, { adults: 3 })
  await take(2, { adults: 2, children: 1 })
  assert.ok(await free(2) >= 0, 'more guests than seats')
  await Promise.all(Array.from({ length: 8 }, () => take(2)))
  const busy = (await ask('GET', '/trips')).status === 429
  assert.ok(await (busy ? await again(ship) : { free }).free(2) >= 0, 'more guests than seats')
}

export async function guestsForEverybody() {
  const { ask, take } = await open()
  const { json } = await take(1, { name: 'Greta Lund' })
  for (const headers of [{}, { 'x-crew': '' }, { 'x-crew': 'anchor' }]) {
    const { text } = await ask('GET', '/trips/1/guests', undefined, headers)
    assert.ok(!text.includes('Greta') && !text.includes(json.code), 'everybody reads the guests')
  }
  assert.ok(!(await ask('GET', '/trips')).text.includes('Greta'))
}

export async function moneyBackTwice() {
  const { code, pay, back, till } = await open()
  const [ann, ben] = [await code(1, { adults: 2 }), await code(1, { name: 'Ben Holm' })]
  await pay(ann)
  await pay(ben)
  for (let i = 0; i < 3; i++) await back(ann)
  assert.equal(await till(), 1200, 'the money of one ticket leaves the till more than once')
  await pay(ann)
  assert.equal(await till(), 1200, 'a ticket that was given back is paid')
}

export async function nameWithoutAnEnd() {
  const { ask, take } = await open()
  for (const name of ['x'.repeat(81), 'x'.repeat(900_000)]) assert.notEqual((await take(1, { name })).status, 201, `${name.length} letters are a name`)
  assert.ok((await ask('GET', '/trips/1/guests', undefined, crew)).text.length < 5000)
}

export async function tripsFromOneSide() {
  const { ask } = await open()
  const from = async (query) => (await ask('GET', `/trips${query}`)).json.map(({ id, free }) => [id, free])
  assert.deepEqual(await from('?from=island'), [[2, 5]])
  assert.deepEqual(await from('?from=harbour'), [[1, 40], [3, 40]])
  assert.deepEqual(await from('?from=moon'), [])
  assert.deepEqual(await from(''), [[1, 40], [2, 5], [3, 40]])
}

export async function ticketIsTaken() {
  const { ask, take, free } = await open()
  const { status, json } = await take(1, { name: 'Zoë Ångström-Müller', adults: 2, children: 3 })
  assert.equal(status, 201)
  assert.deepEqual([json.trip, json.name, json.adults, json.children, json.cents, json.state], [1, 'Zoë Ångström-Müller', 2, 3, 4200, 'open'])
  assert.deepEqual((await ask('GET', `/tickets/${json.code}`)).json, json)
  assert.equal(await free(1), 35)
  assert.equal((await take(1, { name: 'ö'.repeat(80), adults: 20 })).status, 201)
  assert.equal((await take(1, { adults: 0, children: 1 })).status, 201, 'a child comes alone')
}

export async function lastSeats() {
  const { take, free } = await open()
  assert.equal((await take(2, { adults: 3, children: 2 })).status, 201)
  assert.equal(await free(2), 0)
  assert.equal((await take(2)).status, 409)
}

export async function ticketIsGivenBack() {
  const { code, back, free, till } = await open()
  const ann = await code(2, { adults: 5 })
  const { status, json } = await back(ann)
  assert.deepEqual([status, json.state], [200, 'back'])
  assert.deepEqual([await free(2), await till()], [5, 0])
}

export async function paidTicketIsGivenBack() {
  const { code, pay, back, till, ask } = await open()
  const ann = await code(1, { adults: 2, children: 1 })
  assert.equal((await pay(ann)).json.state, 'paid')
  assert.equal(await till(), 3000)
  assert.equal((await pay(ann)).status, 409)
  assert.equal((await back(ann)).status, 200)
  assert.equal(await till(), 0)
  assert.equal((await ask('GET', `/tickets/${ann}`)).json.state, 'back')
}

export async function crewSeesTheGuests() {
  const { ask, take } = await open()
  await take(1, { name: 'Greta Lund' })
  await take(3, { name: 'Ben Holm' })
  const { status, json } = await ask('GET', '/trips/1/guests', undefined, crew)
  assert.equal(status, 200)
  assert.deepEqual(json.map(({ name }) => name), ['Greta Lund'])
}

export async function wrongRequests() {
  const { ask, take, back } = await open()
  assert.equal((await take(9)).status, 404)
  assert.equal((await take(1, { name: '' })).status, 400)
  assert.equal((await back('nothing')).status, 404)
  assert.equal((await ask('GET', '/till')).status, 401)
}

export async function afterARestart() {
  const first = await open()
  const ann = await first.code(2, { adults: 2 })
  await first.pay(ann)
  await first.stop()
  const { ask, till, free } = await open(first.folder)
  assert.equal((await ask('GET', `/tickets/${ann}`)).json.state, 'paid')
  assert.deepEqual([await till(), await free(2)], [2400, 3])
}
