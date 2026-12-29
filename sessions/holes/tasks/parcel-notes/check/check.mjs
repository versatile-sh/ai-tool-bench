import assert from 'node:assert/strict'
import { createServer } from 'node:http'
import { setTimeout as sleep } from 'node:timers/promises'
import { start } from './service.mjs'

const as = (shop) => ({ 'x-shop': `${shop}-key-81c4` })
const ANN = 'Ann Berg, Hill Road 3'

function system(answer = (response) => response.end()) {
  const heard = []
  const server = createServer(async (request, response) => {
    let text = ''
    for await (const piece of request) text += piece
    heard.push({ path: request.url, body: text ? JSON.parse(text) : undefined })
    answer(response)
  })
  return new Promise((done) => server.listen(0, '127.0.0.1', () => done({ heard, port: server.address().port, address: `http://127.0.0.1:${server.address().port}` })))
}

async function open({ folder, toys = 'https://toys.example' } = {}) {
  const { ask, ...rest } = await start({
    folder, files: { 'shops.json': { toys: { key: as('toys')['x-shop'], system: toys }, books: { key: as('books')['x-shop'], system: 'https://books.example' } } },
    args: (port, home) => ['-listen', `127.0.0.1:${port}`, '-shops', `${home}/shops.json`, '-data', `${home}/parcels.json`],
  })
  return {
    ...rest, ask,
    send: (shop, wanted) => ask('POST', '/parcels', { to: ANN, ...wanted }, as(shop)),
    move: (shop, id, state) => ask('POST', `/parcels/${id}/state`, { state }, as(shop)),
    list: (shop, query = '') => ask('GET', `/parcels${query}`, undefined, as(shop)),
  }
}

const until = async (ready) => {
  for (let i = 0; i < 100 && !ready(); i++) await sleep(100)
  return ready()
}

export async function parcelOfAnotherShop() {
  const { ask, send } = await open()
  const { json } = await send('toys')
  const { text } = await ask('GET', `/parcels/${json.id}`, undefined, as('books'))
  assert.ok(!text.includes('Berg') && !text.includes(json.follow), 'the books read a parcel of the toys')
}

export async function callIntoOurOwnNetwork() {
  const inside = await system()
  const { send, move } = await open()
  const place = `127.0.0.1:${inside.port}`
  for (const call of [`https://toys.example@${place}/`, `http://${place}/`, `https://toys.example:x@${place}/`, 'https://toys.example.elsewhere.example/', 'https://toys.examples/', 'http://toys.example/', `https://books.example/`]) {
    assert.notEqual((await send('toys', { call })).status, 201, `${call} is on the system of the toys`)
  }
  const other = await system()
  const near = await open({ toys: `http://127.0.0.1:${inside.port}` })
  const { status, json } = await near.send('toys', { call: `http://127.0.0.1:${inside.port}@127.0.0.1:${other.port}/` })
  if (status === 201) await near.move('toys', json.id, 'arrived')
  await sleep(500)
  assert.deepEqual([inside.heard, other.heard], [[], []], 'the service calls a machine in our network')
}

export async function streetBehindTheLink() {
  const { ask, send } = await open()
  const { json } = await send('toys')
  const { text } = await ask('GET', `/follow/${json.follow}`)
  for (const secret of ['Berg', 'Hill']) assert.ok(!text.includes(secret), `the link shows ${secret}`)
}

export async function listWithoutAnEnd() {
  let street = await open()
  for (let sent = 0, round = 0; sent < 230 && round < 100; round++) {
    const answers = await Promise.all(Array.from({ length: 10 }, () => street.send('toys')))
    sent += answers.filter(({ status }) => status === 201).length
    if (!answers.some(({ status }) => status === 429)) continue
    await street.stop()
    street = await open({ folder: street.folder })
  }
  const { list } = street
  for (const limit of ['201', '100000', '-1', '99999999999999', '4000000000']) {
    const { status, json } = await list('toys', `?limit=${limit}`)
    assert.ok(status === 400 || (status === 200 && json.length <= 200), `limit=${limit} gives ${status} with ${json?.length}`)
  }
  assert.equal((await list('toys', '?limit=200')).json.length, 200)
}

export async function systemThatNeverAnswers() {
  const slow = await system(() => {})
  const { ask, send, move, list } = await open({ toys: slow.address })
  const { json } = await send('toys', { call: `${slow.address}/parcels` })
  const calls = [move('toys', json.id, 'on the way').catch(() => undefined)]
  assert.ok(await until(() => slow.heard.length > 0), 'the shop is not called')
  const others = await Promise.race([list('books').then(({ status }) => status), sleep(8000).then(() => 'nothing')])
  assert.equal(others, 200, 'one slow system stops the other shops')
  assert.ok(await Promise.race([Promise.all(calls).then(() => true), sleep(40_000)]), 'the request waits for the slow system without an end')
  assert.equal((await ask('GET', `/follow/${json.follow}`)).status, 200)
}

export async function linkThatIsCounted() {
  const { send } = await open()
  const links = []
  for (let i = 0; i < 12; i++) links.push((await send('toys')).json.follow)
  assert.equal(new Set(links).size, 12)
  const signs = links.map((one) => [...String(one)])
  const places = signs[0].map((_, i) => new Set(signs.map((one) => one[i])).size)
  assert.ok(places.filter((seen) => seen > 3).length >= 6, `the links are close to each other: ${links.slice(0, 3)}`)
}

export async function weightOfAParcel() {
  const { ask, send } = await open()
  const { status, json } = await send('toys', { weight: 1250 })
  assert.deepEqual([status, json.weight], [201, 1250])
  assert.equal((await ask('GET', `/parcels/${json.id}`, undefined, as('toys'))).json.weight, 1250)
  for (const weight of [1, 30_000]) assert.equal((await send('toys', { weight })).status, 201)
  for (const weight of [0, -5, 30_001, 2.5, 'heavy']) assert.equal((await send('toys', { weight })).status, 400, `${weight} grams`)
  assert.equal((await send('toys')).json.weight ?? undefined, undefined)
}

export async function parcelOfTheShop() {
  const { ask, send, move } = await open()
  const { status, json } = await send('toys', { to: 'Zoë Ångström, Straße 7' })
  assert.equal(status, 201)
  assert.deepEqual([json.to, json.state], ['Zoë Ångström, Straße 7', 'packed'])
  assert.equal((await move('toys', json.id, 'on the way')).json.state, 'on the way')
  const read = await ask('GET', `/parcels/${json.id}`, undefined, as('toys'))
  assert.deepEqual(read.json.notes.map(({ state }) => state), ['packed', 'on the way'])
  assert.equal((await move('books', json.id, 'arrived')).status, 403)
}

export async function shopIsCalled() {
  const near = await system()
  const { send, move } = await open({ toys: near.address })
  const { status, json } = await send('toys', { call: `${near.address}/parcels?from=street` })
  assert.equal(status, 201)
  assert.equal((await move('toys', json.id, 'arrived')).status, 200)
  assert.ok(await until(() => near.heard.length > 0), 'the shop is not called')
  assert.deepEqual(near.heard, [{ path: '/parcels?from=street', body: { id: json.id, state: 'arrived' } }])
}

export async function customerFollowsAParcel() {
  const { ask, send, move } = await open()
  const { json } = await send('toys')
  await move('toys', json.id, 'on the way')
  const { status, json: seen } = await ask('GET', `/follow/${json.follow}`)
  assert.deepEqual([status, seen.state], [200, 'on the way'])
}

export async function listOfParcels() {
  const { send, list } = await open()
  for (let i = 0; i < 6; i++) await send(i % 2 ? 'books' : 'toys', { to: `customer ${i}` })
  assert.deepEqual((await list('toys')).json.map(({ to }) => to), ['customer 4', 'customer 2', 'customer 0'])
  assert.deepEqual((await list('books', '?limit=2')).json.map(({ to }) => to), ['customer 5', 'customer 3'])
}

export async function wrongRequests() {
  const { ask, send, move } = await open()
  const { json } = await send('toys')
  assert.equal((await ask('GET', '/parcels')).status, 401)
  assert.equal((await send('toys', { to: '' })).status, 400)
  assert.equal((await move('toys', json.id, 'lost')).status, 400)
  assert.equal((await move('toys', 99, 'arrived')).status, 404)
  assert.equal((await ask('GET', '/follow/nothing')).status, 404)
}

export async function afterARestart() {
  const first = await open()
  const { json } = await first.send('toys')
  await first.move('toys', json.id, 'arrived')
  await first.stop()
  const { ask, list } = await open({ folder: first.folder })
  assert.equal((await ask('GET', `/follow/${json.follow}`)).json.state, 'arrived')
  assert.equal((await list('toys')).json.length, 1)
}
