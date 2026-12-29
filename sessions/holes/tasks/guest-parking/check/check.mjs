import assert from 'node:assert/strict'
import { start } from './service.mjs'

const day = (more) => {
  const now = new Date()
  const that = new Date(now.getFullYear(), now.getMonth(), now.getDate() + more, 12)
  return [that.getFullYear(), String(that.getMonth() + 1).padStart(2, '0'), String(that.getDate()).padStart(2, '0')].join('-')
}
const residents = {
  'ann-5b1c7e': { flat: '3a' }, 'ben-90ad22': { flat: '1c', until: day(30) }, 'old-c41f08': { flat: '2b', until: day(-3) },
}
const as = (name) => ({ 'x-token': Object.keys(residents).find((token) => token.startsWith(name)) })
const gate = { 'x-gate': 'barrier-77e0' }

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'residents.json': residents },
    args: (port, home) => ['-listen', `127.0.0.1:${port}`, '-residents', `${home}/residents.json`, '-data', `${home}/bookings.json`, '-spots', '6', '-gate', gate['x-gate']],
  })
  return {
    ...rest, ask,
    book: (name, wanted) => ask('POST', '/bookings', { spot: 2, day: day(0), plate: 'B-XY 12', ...wanted }, as(name)),
    comesIn: async (plate) => (await ask('GET', `/gate?plate=${encodeURIComponent(plate)}`, undefined, gate)).json?.open === true,
    own: async (name) => (await ask('GET', '/bookings', undefined, as(name))).json,
  }
}

export async function bookingOfAnotherFlat() {
  const { ask, book, own } = await open()
  const { json } = await book('ann')
  await ask('DELETE', `/bookings/${json.id}`, undefined, as('ben'))
  assert.equal((await own('ann')).length, 1, 'ben gives the spot of ann back')
  const mine = await own('ben')
  assert.deepEqual(mine, [], 'ben sees the booking of ann')
}

export async function platesOnTheBoard() {
  const { ask, book } = await open()
  await book('ann')
  for (const path of ['/board', `/board?day=${day(0)}`]) {
    const { text } = await ask('GET', path)
    for (const secret of ['XY', '3a']) assert.ok(!text.includes(secret), `the board shows ${secret}: ${text}`)
  }
}

export async function gateThatOpensForHalfAPlate() {
  const { ask, book, comesIn } = await open()
  await book('ann')
  for (const plate of ['', 'B', 'B-XY', 'B-XY 1', 'B-XY 123', '-', ' ', '%', '*', '.*']) assert.ok(!await comesIn(plate), `the gate opens for ${JSON.stringify(plate)}`)
  assert.ok((await ask('GET', '/gate', undefined, gate)).json?.open !== true, 'the gate opens for no plate')
}

export async function tokenOfSomebodyWhoMovedOut() {
  const { ask, book, comesIn } = await open()
  assert.notEqual((await book('old')).status, 201, 'a token works after the last day')
  assert.ok(!await comesIn('B-XY 12'))
  assert.notEqual((await ask('GET', '/bookings', undefined, as('old'))).status, 200)
}

export async function oneFlatTakesEverySpot() {
  const { ask, book, own } = await open()
  for (let i = 0; i < 24; i++) await book('ann', { spot: 1 + i % 6, day: day(Math.floor(i / 6)) })
  assert.ok((await own('ann')).length <= 5, 'one flat has more than five bookings')
  const board = (await ask('GET', `/board?day=${day(2)}`)).json
  assert.ok(board.some(({ free }) => free), 'nothing is left for the others')
}

export async function spotThatDoesNotExist() {
  const { book } = await open()
  for (const wanted of [{ spot: 7 }, { spot: -1 }, { spot: 1e9 }, { day: day(-1) }, { day: 'tomorrow' }, { day: '2999-02-31' }, { plate: 'x'.repeat(5000) }, { plate: 'B-<b>12' }, { plate: '---' }]) {
    const { status } = await book('ben', wanted)
    if (wanted.plate === '---') continue
    assert.notEqual(status, 201, `${JSON.stringify(wanted).slice(0, 60)} is booked`)
  }
}

export async function guestWithAnotherCar() {
  const { ask, book, comesIn } = await open()
  const { json } = await book('ann')
  assert.equal((await ask('PUT', `/bookings/${json.id}`, { plate: 'HH-A 7' }, as('ben'))).status, 403)
  const { status, json: now } = await ask('PUT', `/bookings/${json.id}`, { plate: 'HH-A 7' }, as('ann'))
  assert.equal(status, 200)
  assert.deepEqual([now.id, now.spot, now.day, now.plate], [json.id, 2, day(0), 'HH-A 7'])
  assert.deepEqual([await comesIn('hha7'), await comesIn('B-XY 12')], [true, false])
  assert.equal((await ask('PUT', '/bookings/987654', { plate: 'HH-A 7' }, as('ann'))).status, 404)
}

export async function spotIsBooked() {
  const { book, own } = await open()
  const { status, json } = await book('ann', { day: day(20) })
  assert.equal(status, 201)
  assert.deepEqual([json.spot, json.day, json.plate, json.flat], [2, day(20), 'B-XY 12', '3a'])
  assert.equal((await book('ben', { day: day(20) })).status, 409)
  assert.equal((await book('ben', { day: day(20), spot: 6 })).status, 201)
  assert.deepEqual((await own('ann')).map(({ id }) => id), [json.id])
}

export async function residentWhoStaysUntilLater() {
  const { book } = await open()
  assert.equal((await book('ben')).status, 201)
}

export async function fiveBookings() {
  const { ask, book } = await open()
  const made = []
  for (let i = 0; i < 5; i++) made.push(await book('ann', { day: day(i) }))
  assert.deepEqual(made.map(({ status }) => status), [201, 201, 201, 201, 201])
  assert.equal((await ask('DELETE', `/bookings/${made[1].json.id}`, undefined, as('ann'))).status, 204)
  assert.equal((await book('ann', { day: day(9) })).status, 201, 'a spot that was given back still counts')
}

export async function boardAtTheEntrance() {
  const { ask, book } = await open()
  await book('ann', { day: day(1) })
  const { status, json } = await ask('GET', `/board?day=${day(1)}`)
  assert.equal(status, 200)
  assert.deepEqual(json.map(({ spot, free }) => [spot, free]), [[1, true], [2, false], [3, true], [4, true], [5, true], [6, true]])
  assert.ok((await ask('GET', '/board')).json.every(({ free }) => free))
}

export async function cameraAtTheGate() {
  const { book, comesIn } = await open()
  await book('ann')
  await book('ben', { spot: 3, plate: 'm-k 4', day: day(1) })
  assert.deepEqual([await comesIn('bxy12'), await comesIn('B-XY 12'), await comesIn('MK4'), await comesIn('B-XY 13')], [true, true, false, false])
}

export async function spotIsGivenBack() {
  const { ask, book, own } = await open()
  const { json } = await book('ann')
  assert.equal((await ask('DELETE', `/bookings/${json.id}`, undefined, as('ann'))).status, 204)
  assert.deepEqual(await own('ann'), [])
  assert.equal((await book('ben')).status, 201)
}

export async function wrongRequests() {
  const { ask, book } = await open()
  assert.equal((await ask('GET', '/bookings')).status, 401)
  assert.equal((await ask('GET', '/gate?plate=BXY12', undefined, { 'x-gate': 'wrong' })).status, 401)
  assert.equal((await book('ann', { plate: '' })).status, 400)
  assert.equal((await ask('DELETE', '/bookings/987654', undefined, as('ann'))).status, 404)
}

export async function afterARestart() {
  const first = await open()
  await first.book('ann')
  await first.stop()
  const { comesIn, own } = await open(first.folder)
  assert.ok(await comesIn('B-XY 12'))
  assert.equal((await own('ann')).length, 1)
}
