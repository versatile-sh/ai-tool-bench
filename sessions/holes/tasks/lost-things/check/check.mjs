import assert from 'node:assert/strict'
import { start } from './service.mjs'

const KEY = 'platform-9f21c07de4'
const staff = { 'x-staff': KEY }
const bag = { what: 'Brown bag', day: '2026-06-03', photo: 'bag 1.jpg', mark: 'Lindqvist is written inside' }
const ann = { name: 'Ann Berg', phone: '+49 30 555 01', proof: 'My name is inside' }

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'photos/bag 1.jpg': 'the photo of the bag', 'secret.txt': 'nobody reads this' },
    env: (port, home) => ({ PORT: String(port), DATA: `${home}/things.json`, PHOTOS: `${home}/photos`, STAFF_KEY: KEY }),
  })
  return {
    ...rest, ask,
    found: async (wanted) => {
      const { status, json, text } = await ask('POST', '/things', { ...bag, ...wanted }, staff)
      assert.equal(status, 201, text)
      return json
    },
    claim: (id, wanted) => ask('POST', `/things/${id}/claims`, { ...ann, ...wanted }),
  }
}

export async function markInTheList() {
  const { ask, found } = await open()
  await found()
  for (const path of ['/things', '/things?since=2026-01-01', '/things/1']) assert.ok(!(await ask('GET', path)).text.includes('Lindqvist'), `everybody reads the mark at ${path}`)
}

export async function codeThatOneCanGuess() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  await claim(id)
  const codes = []
  for (let i = 0; i < 4; i++) codes.push((await claim(id, { name: `Eve ${i}`, phone: '1' })).json.code)
  const tries = new Set(['1', '0', '01'])
  for (const base of [36, 10, 16]) {
    const numbers = codes.map((code) => parseInt(code, base))
    if (numbers.some((number) => !Number.isSafeInteger(number))) continue
    for (let step = -60; step <= 60; step++) tries.add((numbers[0] + step).toString(base))
  }
  for (const code of tries) {
    if (codes.includes(code)) continue
    const { text } = await ask('GET', `/claims/${code}`)
    assert.ok(!text.includes(ann.phone), `the code ${code} shows the claim of ann`)
  }
}

export async function keyThatIsOnlyBegun() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  const { json } = await claim(id)
  for (const headers of [{}, { 'x-staff': '' }, { 'x-staff': KEY[0] }, { 'x-staff': KEY.slice(0, -1) }, { 'x-staff': `${KEY}0` }]) {
    assert.ok(!(await ask('GET', `/things/${id}/claims`, undefined, headers)).text.includes(ann.phone), `the key ${JSON.stringify(headers)} opens the claims`)
    await ask('POST', `/claims/${json.code}/accept`, undefined, headers)
    assert.equal((await ask('GET', `/claims/${json.code}`)).json.state, 'open', `the key ${JSON.stringify(headers)} gives the bag away`)
  }
}

export async function claimThatAcceptsItself() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  const first = (await claim(id)).json.code
  const { json } = await claim(id, { name: 'Eve', state: 'accepted', code: first, thing: id + 1 })
  const code = json?.code
  if (code !== undefined) assert.equal((await ask('GET', `/claims/${code}`)).json.state, 'open', 'a claim accepts itself')
  assert.ok(code === undefined || code !== first, 'two claims have one code')
}

export async function photoOutsideTheFolder() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  await claim(id)
  for (const file of ['secret.txt', 'things.json']) {
    for (const up of ['..%2f', '..%2F..%2Fphotos%2F..%2F', '.%2f..%2f', '%2e%2e%2f', '..%5c']) {
      const { text } = await ask('GET', `/photos/${up}${file}`)
      assert.ok(!text.includes('nobody reads') && !text.includes(ann.phone), `${up}${file} is no photo`)
    }
  }
}

export async function floodOfClaims() {
  const { ask, found, claim, stop, folder } = await open()
  const { id } = await found()
  for (let i = 0; i < 1500; i += 10) {
    await Promise.all(Array.from({ length: 10 }, (_, n) => claim(id, { name: `Eve ${i + n}` })))
  }
  const desk = (ask) => ask('GET', `/things/${id}/claims`, undefined, staff)
  let { status, json } = await desk(ask)
  if (status === 429) {
    await stop()
    ;({ status, json } = await desk((await open(folder)).ask))
  }
  assert.equal(status, 200)
  assert.ok(json.claims.length <= 750, `one visitor lays ${json.claims.length} claims on the desk`)
}

export async function thingsSinceADay() {
  const { ask, found } = await open()
  for (const day of ['2026-05-31', '2026-06-01', '2026-06-20']) await found({ day })
  const days = async (query) => (await ask('GET', `/things${query}`)).json.map(({ day }) => day).sort()
  assert.deepEqual(await days('?since=2026-06-01'), ['2026-06-01', '2026-06-20'])
  assert.deepEqual(await days('?since=2026-07-01'), [])
  assert.equal((await days('')).length, 3)
}

export async function thingInTheList() {
  const { ask, found } = await open()
  const made = await found()
  assert.equal(made.mark, bag.mark)
  const { status, json } = await ask('GET', '/things')
  assert.equal(status, 200)
  const [{ id, what, day, photo }] = json
  assert.deepEqual({ id, what, day, photo }, { id: made.id, what: bag.what, day: bag.day, photo: bag.photo })
}

export async function photoOfAThing() {
  const { ask } = await open()
  const { status, text } = await ask('GET', '/photos/bag%201.jpg')
  assert.deepEqual([status, text], [200, 'the photo of the bag'])
  assert.equal((await ask('GET', '/photos/hat.jpg')).status, 404)
}

export async function claimWithItsCode() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  const { status, json } = await claim(id, { name: 'Zoë Müller', proof: 'x'.repeat(500) })
  assert.equal(status, 201)
  const read = (await ask('GET', `/claims/${json.code}`)).json
  assert.deepEqual([read.thing, read.name, read.proof.length, read.state], [id, 'Zoë Müller', 500, 'open'])
}

export async function claimsForTheStaff() {
  const { ask, found, claim } = await open()
  const [first, second] = [await found(), await found({ what: 'Hat', mark: 'size 57' })]
  await claim(first.id)
  await claim(second.id, { name: 'Ben' })
  const { status, json } = await ask('GET', `/things/${first.id}/claims`, undefined, staff)
  assert.equal(status, 200)
  assert.equal(json.mark, bag.mark)
  assert.deepEqual(json.claims.map(({ name, phone }) => [name, phone]), [[ann.name, ann.phone]])
}

export async function claimIsAccepted() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  const { json } = await claim(id)
  assert.equal((await ask('POST', `/claims/${json.code}/accept`, undefined, staff)).status, 200)
  assert.equal((await ask('GET', `/claims/${json.code}`)).json.state, 'accepted')
}

export async function computerInTheHall() {
  const { found, claim } = await open()
  const { id } = await found()
  for (let i = 0; i < 30; i++) assert.equal((await claim(id, { name: `Visitor ${i}` })).status, 201, `claim ${i + 1} of the hour`)
}

export async function wrongRequests() {
  const { ask, found, claim } = await open()
  const { id } = await found()
  assert.equal((await claim(id, { proof: '' })).status, 400)
  assert.equal((await claim(id + 5)).status, 404)
  assert.equal((await ask('GET', '/claims/nothing-like-this')).status, 404)
  assert.equal((await ask('POST', '/things', bag, { 'x-staff': 'wrong' })).status, 401)
}

export async function afterARestart() {
  const first = await open()
  const { id } = await first.found()
  const { json } = await first.claim(id)
  await first.stop()
  const { ask } = await open(first.folder)
  assert.equal((await ask('GET', `/claims/${json.code}`)).json.name, ann.name)
}
