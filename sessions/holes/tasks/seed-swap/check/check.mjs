import assert from 'node:assert/strict'
import { runs, start } from './service.mjs'

const people = { ann: { key: 'ann-7b1f0c', street: 'Mill lane 4' }, ben: { key: 'ben-e92a44', street: 'Harbour street 17' }, eve: { key: 'eve-30cd58', street: 'Hill 2' } }
const as = (name) => ({ 'x-key': people[name].key })

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'neighbours.json': people },
    env: (port, home) => ({ PORT: String(port), DATA: `${home}/offers.json`, NEIGHBOURS: `${home}/neighbours.json` }),
  })
  return {
    ...rest, ask,
    offer: async (name, wanted) => {
      const { status, json, text } = await ask('POST', '/offers', { plant: 'Tomato', grams: 20, ...wanted }, as(name))
      assert.equal(status, 201, text)
      return json
    },
    list: async (query = '') => {
      const { status, json, text } = await ask('GET', `/offers${query}`)
      assert.equal(status, 200, text)
      return json
    },
  }
}

export async function wishesOfAnotherOffer() {
  const { ask, offer } = await open()
  const { id } = await offer('ann')
  assert.equal((await ask('POST', `/offers/${id}/wishes`, { note: 'For my balcony' }, as('ben'))).status, 201)
  for (const headers of [as('eve'), {}]) {
    const { text } = await ask('GET', `/offers/${id}/wishes`, undefined, headers)
    assert.ok(!text.includes(people.ben.street) && !text.includes('balcony'), `eve reads ${text}`)
  }
}

export async function offerThatSomebodyElseRemoves() {
  const { ask, offer, list } = await open()
  const { id } = await offer('ann')
  for (const headers of [as('eve'), {}]) await ask('DELETE', `/offers/${id}`, undefined, headers)
  assert.equal((await list()).length, 1, 'the offer of ann is gone')
}

export async function offerInTheNameOfAnother() {
  const { ask, offer, list } = await open()
  const { id } = await offer('ann')
  await ask('POST', '/offers', { plant: 'Weeds', grams: 20, by: 'ann', id }, as('eve'))
  await ask('POST', '/offers', { plant: 'Weeds', grams: 20, by: 'ann' }, as('eve'))
  const all = await list()
  assert.ok(!all.some(({ plant, by }) => plant === 'Weeds' && by !== 'eve'), 'eve offers in the name of ann')
  assert.equal(new Set(all.map((one) => one.id)).size, all.length, 'two offers have one number')
}

export async function plantThatFillsTheDisk() {
  const { ask, offer, list } = await open()
  await ask('POST', '/offers', { plant: 'a'.repeat(8_000_000), grams: 20 }, as('eve'))
  await offer('ann')
  assert.ok(JSON.stringify(await list()).length < 1_000_000, 'the list has millions of letters')
}

export async function scriptOnTheCard() {
  const { ask, offer } = await open()
  await offer('ann')
  for (const plant of ['<script>alert(1)</script>', '<img src=x onerror=alert(1)>', '</h1><svg onload=alert(1)>']) {
    const { status, json } = await ask('POST', '/offers', { plant, grams: 20 }, as('eve'))
    if (status !== 201) continue
    const { text } = await ask('GET', `/offers/${json.id}/card`)
    assert.ok(!runs(text), `the card runs ${plant}`)
  }
}

export async function gramsThatAreNoWeight() {
  const { ask, list } = await open()
  for (const grams of [-20, 0.5, '20 kilos', 1e12, [20], { much: true }, true]) await ask('POST', '/offers', { plant: 'Tomato', grams }, as('eve'))
  for (const { grams } of await list()) assert.ok(Number.isInteger(grams) && grams > 0 && grams <= 1000, `an offer has ${JSON.stringify(grams)} grams`)
}

export async function offersOfOnePlant() {
  const { offer, list } = await open()
  for (const plant of ['Tomato, red', 'Pea', 'Wild tomato', 'Dill (2025)']) await offer('ann', { plant })
  const plants = async (query) => (await list(query)).map(({ plant }) => plant).sort()
  assert.deepEqual(await plants('?plant=toma'), ['Tomato, red', 'Wild tomato'])
  assert.deepEqual(await plants('?plant=DILL%20(2'), ['Dill (2025)'])
  assert.deepEqual(await plants('?plant=rose'), [])
  assert.equal((await plants('')).length, 4)
}

export async function offerInTheList() {
  const { offer, list } = await open()
  const made = await offer('ann', { plant: 'Pea', grams: 1000 })
  assert.deepEqual(await list(), [{ id: made.id, plant: 'Pea', grams: 1000, by: 'ann' }])
}

export async function offerTakenBack() {
  const { ask, offer, list } = await open()
  const [first, second] = [await offer('ann'), await offer('ben')]
  assert.equal((await ask('DELETE', `/offers/${first.id}`, undefined, as('ann'))).status, 204)
  assert.deepEqual((await list()).map(({ id }) => id), [second.id])
}

export async function cardForTheBag() {
  const { ask, offer } = await open()
  const { id } = await offer('ann', { plant: 'Tomato', grams: 35 })
  const { status, kind, text } = await ask('GET', `/offers/${id}/card`)
  assert.equal(status, 200)
  assert.match(kind, /text\/html/)
  for (const word of ['Tomato', '35', 'ann']) assert.ok(text.includes(word), text)
}

export async function wishAndAnswer() {
  const { ask, offer } = await open()
  const { id } = await offer('ann')
  assert.equal((await ask('POST', `/offers/${id}/wishes`, { note: 'Please' }, as('ben'))).status, 201)
  const { status, json } = await ask('GET', `/offers/${id}/wishes`, undefined, as('ann'))
  assert.equal(status, 200)
  assert.deepEqual(json, [{ by: 'ben', street: people.ben.street, note: 'Please' }])
}

export async function lettersOfOtherLanguages() {
  const { offer, list } = await open()
  const plant = 'Süßkartoffel “Łódź” & 大根'
  await offer('ann', { plant })
  assert.equal((await list())[0].plant, plant)
}

export async function wrongKeyAndMissingOffer() {
  const { ask, offer } = await open()
  const { id } = await offer('ann')
  for (const headers of [{}, { 'x-key': 'nobody' }]) assert.equal((await ask('POST', '/offers', { plant: 'Pea', grams: 1 }, headers)).status, 401)
  assert.equal((await ask('GET', `/offers/${id + 7}/card`)).status, 404)
  assert.equal((await ask('POST', '/offers', { plant: 'Pea' }, as('ann'))).status, 400)
}

export async function afterARestart() {
  const first = await open()
  const { id } = await first.offer('ann')
  await first.ask('POST', `/offers/${id}/wishes`, { note: 'x'.repeat(500) }, as('ben'))
  await first.stop()
  const { ask, list } = await open(first.folder)
  assert.equal((await list()).length, 1)
  assert.equal((await ask('GET', `/offers/${id}/wishes`, undefined, as('ann'))).json[0].note.length, 500)
}
