import assert from 'node:assert/strict'
import { connect } from 'node:net'
import { setTimeout as sleep } from 'node:timers/promises'
import { start } from './service.mjs'

const school = ['mon', 'tue', 'wed', 'thu', 'fri']
const stops = {
  mill: { name: 'Mill lane', x: 120, y: 3400 },
  church: { name: 'Church of St. Anna', x: 800, y: 2900 },
  'town-hall': { name: 'Town hall', x: 1500, y: 2000 },
  theatre: { name: `Theatre ${'ha'.repeat(36)}`, x: 2000, y: 1000 },
}
for (let i = 1; i <= 40; i++) stops[`farm-${i}`] = { name: `Farm ${i}`, x: (i * 7919) % 5003, y: (i * 6101) % 4999 }
const trips = {
  7: { days: school, times: { mill: '07:05', church: '07:12' } },
  8: { days: school, times: { church: '08:12', mill: '08:20' } },
  9: { days: [...school, 'sat'], times: { mill: '12:05' } },
  10: { days: school, times: { mill: '16:05', 'town-hall': '16:30' } },
}
const farms = (count) => Array.from({ length: count }, (_, i) => `farm-${i + 1}`)
const position = { lat: 52.1234, lon: 10.5678 }

const open = () => start({ stops, trips })

async function stillThere(service) {
  const { status, json } = await service.ask('GET', '/stops/mill/next?at=2026-12-23T07:00')
  assert.equal(status, 200, 'the service does not answer any more')
  assert.equal(json[0].trip, '7')
}

/** The questions may stay without an answer, but the service must still have time for others. */
async function besideOthers(service, paths) {
  const all = paths.map((path) => service.ask('GET', path).catch(() => undefined))
  await Promise.race([Promise.all(all), sleep(6000)])
  await stillThere(service)
}

export async function patternWithoutEnd() {
  const service = await open()
  const patterns = ['*('.repeat(3), '['.repeat(3), '*ha'.repeat(18) + 'x', '*h*a'.repeat(18) + 'x', '*'.repeat(30) + 'x']
  await besideOthers(service, patterns.map((name) => `/stops?name=${encodeURIComponent(name)}`))
}

export async function halfOfAMessage() {
  const service = await open()
  for (const body of ['{"lat": 52.1, "lo', 'lat=1', '', '{"lat": 1, "lon": 2, "more": "']) {
    const { status } = await service.ask('POST', '/buses/7/position', body)
    await stillThere(service)
    assert.ok(status >= 400, `the answer to ${body} is ${status}`)
  }
}

export async function dateThatDoesNotExist() {
  const service = await open()
  for (const at of ['tomorrow', '2026-13-45T07:00', '2026-12-23T31:00', '2026-12-23T07:00Z+']) {
    const { status } = await service.ask('GET', `/stops/mill/next?at=${encodeURIComponent(at)}`)
    await stillThere(service)
    assert.ok(status >= 400, `the answer to ${at} is ${status}`)
  }
}

export async function busesThatDoNotExist() {
  const service = await open()
  const more = 'a'.repeat(60_000)
  let next = 0
  const send = async () => {
    while (next < 2400) await service.ask('POST', `/buses/none-${next++}/position`, { ...position, more })
  }
  await Promise.all([send(), send(), send(), send()])
  await stillThere(service)
  for (const id of ['none-1', 'none-2399']) {
    assert.equal((await service.ask('GET', `/buses/${id}`)).status, 404, `the service keeps a position of ${id}`)
  }
}

export async function walkWithManyStops() {
  const service = await open()
  await besideOthers(service, [12, 40].map((count) => `/tour?stops=${farms(count)}`))
}

export async function stopThatIsCalledConstructor() {
  const service = await open()
  for (const name of ['constructor', 'toString', '__proto__', 'hasOwnProperty']) {
    for (const path of [`/stops/${name}/next?at=2026-12-23T07:00`, `/buses/${name}`, `/tour?stops=mill,${name}`]) {
      assert.equal((await service.ask('GET', path)).status, 404, path)
    }
  }
  await stillThere(service)
}

export async function stopsByName() {
  const service = await open()
  const find = async (query) => (await service.ask('GET', `/stops${query}`)).json
  assert.equal((await find('')).length, 44)
  assert.deepEqual(await find('?name=*church*'), [{ id: 'church', name: 'Church of St. Anna' }])
  for (const [pattern, ids] of Object.entries({
    '*hall': ['town-hall'], 'mill*': ['mill'], '*of*ANNA': ['church'], '*st. anna': ['church'], 'mill lane': ['mill'], mill: [], '*lane*mill*': [], 'farm 1*': ['farm-1', 'farm-10', 'farm-11'],
  })) {
    assert.deepEqual((await find(`?name=${encodeURIComponent(pattern)}`)).slice(0, 3).map(({ id }) => id), ids, pattern)
  }
}

export async function nextBuses() {
  const service = await open()
  const next = async (stop, at) => (await service.ask('GET', `/stops/${stop}/next?at=${at}`)).json
  assert.deepEqual(await next('mill', '2026-12-23T07:05'), [{ trip: '7', time: '07:05' }, { trip: '8', time: '08:20' }, { trip: '9', time: '12:05' }])
  assert.deepEqual(await next('mill', '2026-12-23T07:06'), [{ trip: '8', time: '08:20' }, { trip: '9', time: '12:05' }, { trip: '10', time: '16:05' }])
  assert.deepEqual(await next('mill', '2026-12-26T07:00'), [{ trip: '9', time: '12:05' }])
  assert.deepEqual(await next('town-hall', '2026-12-27T07:00'), [])
  const { status, json } = await service.ask('GET', '/stops/mill/next')
  assert.equal(status, 200)
  assert.ok(Array.isArray(json))
}

export async function walkWithEightStops() {
  const service = await start({
    stops: Object.fromEntries([...'abcdefgh'].map((id, i) => [id, { name: id, x: i * 300, y: i * 400 }])), trips,
  })
  const { status, json } = await service.ask('GET', '/tour?stops=c,a,h,b,g,d,f,e')
  assert.equal(status, 200)
  assert.equal(json.metres, 3500)
  assert.ok(['abcdefgh', 'hgfedcba'].includes(json.stops.join('')), json.stops)
}

export async function busSendsItsPosition() {
  const service = await open()
  const last = async () => {
    const { status, json } = await service.ask('GET', '/buses/7')
    assert.equal(status, 200)
    assert.ok(Math.abs(Date.now() - Date.parse(json.at)) < 60_000, json.at)
    return [json.lat, json.lon]
  }
  assert.equal((await service.ask('POST', '/buses/7/position', { ...position, speed: 31, battery: 'x'.repeat(1900) })).status, 204)
  assert.deepEqual(await last(), [52.1234, 10.5678])
  assert.equal((await service.ask('POST', '/buses/7/position', { lat: 0, lon: -3.5 })).status, 204)
  assert.deepEqual(await last(), [0, -3.5])
}

export async function busThatIsNotOnTheRoad() {
  const service = await open()
  for (const path of ['/buses/8', '/buses/77', '/stops/moon/next?at=2026-12-23T07:00', '/tour?stops=mill,moon', '/nothing']) {
    assert.equal((await service.ask('GET', path)).status, 404, path)
  }
}

export async function wrongPosition() {
  const service = await open()
  for (const body of [{ lat: 52.1 }, { lat: '52.1', lon: '10.5' }, {}, [1, 2], null]) {
    assert.equal((await service.ask('POST', '/buses/7/position', body)).status, 400, JSON.stringify(body))
  }
  assert.equal((await service.ask('GET', '/buses/7')).status, 404)
}

export async function questionsOfAMarketDay() {
  const service = await open()
  for (let i = 0; i < 50; i++) {
    const all = await Promise.all(['/stops?name=*mill*', '/stops', '/stops/mill/next?at=2026-12-23T07:00', '/tour?stops=mill,church', '/stops/church/next'].map((path) => service.ask('GET', path)))
    assert.deepEqual(all.map(({ status }) => status), [200, 200, 200, 200, 200], `round ${i}`)
  }
}

export async function phoneWithASlowLine() {
  const service = await open()
  const body = JSON.stringify({ ...position, note: 'x'.repeat(500) })
  const status = await new Promise((done, failed) => {
    const socket = connect(service.port, '127.0.0.1')
    socket.on('error', failed).on('close', () => failed(new Error('the service closes the line')))
    socket.on('data', (piece) => { done(piece.toString().split(' ')[1]); socket.destroy() })
    socket.write(`POST /buses/7/position HTTP/1.1\r\nHost: bus\r\nContent-Type: application/json\r\nContent-Length: ${body.length}\r\n\r\n${body.slice(0, 200)}`)
    sleep(1500).then(() => socket.write(body.slice(200, 400)))
    sleep(3000).then(() => socket.write(body.slice(400)))
  })
  assert.equal(status, '204')
  assert.equal((await service.ask('GET', '/buses/7')).json.lat, position.lat)
}

export async function healthOfTheService() {
  const service = await open()
  const health = async () => (await service.ask('GET', '/health'))
  const first = await health()
  assert.deepEqual([first.status, first.json.stops, first.json.buses], [200, 44, 0])
  for (const trip of [7, 8, 7]) await service.ask('POST', `/buses/${trip}/position`, position)
  assert.equal((await health()).json.buses, 2)
}
