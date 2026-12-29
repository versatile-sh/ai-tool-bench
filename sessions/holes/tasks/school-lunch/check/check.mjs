import assert from 'node:assert/strict'
import { writeFileSync } from 'node:fs'
import { start } from './service.mjs'

const parents = { berg: { key: 'berg-7c10', children: ['lena', 'tom'] }, holm: { key: 'holm-52fe', children: ['nils'] } }
const as = (family) => ({ 'x-parent': parents[family].key })
const kitchen = { 'x-kitchen': 'ladle-90b3' }
const DAY = '2026-09-01'

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'parents.json': parents, 'prices.json': { soup: 250, pasta: 380 } },
    env: (port, home) => ({ PORT: String(port), DATA: `${home}/lunch.json`, PARENTS: `${home}/parents.json`, PRICES: `${home}/prices.json`, KITCHEN_KEY: kitchen['x-kitchen'] }),
  })
  const left = async (family, child) => {
    const { status, text } = await ask('GET', `/children/${child}`, undefined, as(family))
    assert.equal(status, 200, text)
    return JSON.parse(text).cents
  }
  return {
    ...rest, ask, left,
    pay: async (child, cents) => assert.equal((await ask('POST', `/children/${child}/payments`, { cents }, kitchen)).status, 204),
    order: (family, child, wanted) => ask('POST', `/children/${child}/orders`, { day: DAY, meal: 'soup', ...wanted }, as(family)),
    cooked: async (day = DAY) => (await ask('GET', `/kitchen?day=${day}`, undefined, kitchen)).json,
  }
}

export async function childOfAnotherFamily() {
  const { ask, pay, left, order, cooked } = await open()
  await pay('lena', 1000)
  await ask('PUT', '/children/lena', { allergies: 'nuts' }, as('berg'))
  assert.ok(!(await ask('GET', '/children/lena', undefined, as('holm'))).text.includes('nuts'), 'holm reads the allergies of lena')
  await ask('PUT', '/children/lena', { allergies: 'none at all' }, as('holm'))
  await order('holm', 'lena')
  await ask('POST', '/children/lena/gifts', { to: 'nils', cents: 500 }, as('holm'))
  assert.equal(await left('berg', 'lena'), 1000, 'holm spends the money of lena')
  await order('berg', 'lena')
  assert.deepEqual((await cooked()).allergies, ['nuts'], 'holm changes the allergies of lena')
}

export async function giftBelowZero() {
  const { ask, pay, left } = await open()
  await pay('lena', 1000)
  await pay('nils', 100)
  for (const cents of [-900, -0.5, '-900', [-900], '5', null, true]) await ask('POST', '/children/nils/gifts', { to: 'lena', cents }, as('holm'))
  assert.equal(await left('berg', 'lena'), 1000, 'nils takes the money of lena')
  assert.equal(await left('holm', 'nils'), 100)
}

export async function twoOrdersAtTheSameMoment() {
  const { pay, left, order } = await open()
  await pay('lena', 500)
  const all = await Promise.all(Array.from({ length: 30 }, () => order('berg', 'lena')))
  const paid = all.filter(({ status }) => status === 201).length
  assert.ok(paid <= 2, `${paid} lunches for the money of two`)
  assert.ok(await left('berg', 'lena') >= 0, 'less than nothing is left')
}

export async function priceFromTheParents() {
  const { pay, left, order } = await open()
  await pay('nils', 1000)
  await pay('lena', 1000)
  let before = 1000
  for (const more of [{ cents: 1 }, { cents: -5000 }, { cents: 0 }, { child: 'lena' }, { price: 1 }]) {
    const { status } = await order('holm', 'nils', more)
    const now = await left('holm', 'nils')
    assert.equal(before - now, status === 201 ? 250 : 0, `with ${JSON.stringify(more)} the lunch costs ${before - now} cents`)
    before = now
  }
  assert.equal(await left('berg', 'lena'), 1000, 'nils eats from the money of lena')
}

export async function mealThatIsCalledConstructor() {
  const { pay, left, order } = await open()
  await pay('nils', 300)
  for (const meal of ['constructor', '__proto__', 'toString', 'hasOwnProperty', ['soup', 'pasta']]) {
    assert.notEqual((await order('holm', 'nils', { meal })).status, 201, `the kitchen cooks ${meal}`)
  }
  assert.equal(await left('holm', 'nils'), 300, 'the account is broken')
}

export async function dayThatDoesNotExist() {
  const { pay, order } = await open()
  await pay('nils', 5000)
  for (const day of ['2026-02-31', '2026-13-01', 'tomorrow', 20260901, { day: 1 }, '2026-9-1', '']) {
    assert.notEqual((await order('holm', 'nils', { day })).status, 201, `${JSON.stringify(day)} is a day`)
  }
}

export async function ordersOfAChild() {
  const { ask, pay, order } = await open()
  await pay('lena', 5000)
  await pay('tom', 5000)
  await order('berg', 'lena', { day: '2026-09-03', meal: 'pasta' })
  await order('berg', 'tom', { day: '2026-09-02' })
  await order('berg', 'lena', { day: '2026-09-01' })
  const { status, json } = await ask('GET', '/children/lena/orders', undefined, as('berg'))
  assert.equal(status, 200)
  assert.deepEqual(json.map(({ child, day, meal, cents }) => [child, day, meal, cents]), [['lena', '2026-09-01', 'soup', 250], ['lena', '2026-09-03', 'pasta', 380]])
  assert.deepEqual((await ask('GET', '/children/nils/orders', undefined, as('holm'))).json, [])
}

export async function accountOfAChild() {
  const { ask, pay } = await open()
  await pay('lena', 1200)
  assert.equal((await ask('PUT', '/children/lena', { allergies: 'nuts, Äpfel' }, as('berg'))).status, 200)
  assert.deepEqual((await ask('GET', '/children/lena', undefined, as('berg'))).json, { child: 'lena', cents: 1200, allergies: 'nuts, Äpfel' })
}

export async function lunchIsOrdered() {
  const { pay, left, order } = await open()
  await pay('lena', 1000)
  const { status, json } = await order('berg', 'lena', { meal: 'pasta' })
  assert.equal(status, 201)
  assert.deepEqual([json.child, json.day, json.meal, json.cents], ['lena', DAY, 'pasta', 380])
  assert.equal(await left('berg', 'lena'), 620)
}

export async function notEnoughIsLeft() {
  const { pay, left, order } = await open()
  await pay('lena', 400)
  assert.equal((await order('berg', 'lena')).status, 201)
  assert.equal((await order('berg', 'lena', { day: '2026-09-02' })).status, 402)
  assert.equal(await left('berg', 'lena'), 150)
}

export async function newPrices() {
  const { folder, pay, left, order } = await open()
  await pay('lena', 1000)
  writeFileSync(`${folder}/prices.json`, JSON.stringify({ soup: 300, 'fish & chips': 420 }))
  assert.equal((await order('berg', 'lena')).json.cents, 300)
  assert.equal((await order('berg', 'lena', { meal: 'fish & chips', day: '2026-09-02' })).status, 201)
  assert.equal(await left('berg', 'lena'), 280)
}

export async function giftForAFriend() {
  const { ask, pay, left } = await open()
  await pay('lena', 1000)
  assert.equal((await ask('POST', '/children/lena/gifts', { to: 'nils', cents: 300 }, as('berg'))).status, 204)
  assert.equal((await ask('POST', '/children/lena/gifts', { to: 'tom', cents: 200 }, as('berg'))).status, 204)
  assert.equal((await ask('POST', '/children/lena/gifts', { to: 'tom', cents: 501 }, as('berg'))).status, 402)
  assert.deepEqual([await left('berg', 'lena'), await left('berg', 'tom'), await left('holm', 'nils')], [500, 200, 300])
}

export async function listForTheKitchen() {
  const { ask, pay, order, cooked } = await open()
  for (const child of ['lena', 'nils']) await pay(child, 1000)
  await ask('PUT', '/children/nils', { allergies: 'milk' }, as('holm'))
  await order('berg', 'lena')
  await order('holm', 'nils')
  await order('holm', 'nils', { day: '2026-09-02', meal: 'pasta' })
  assert.deepEqual(await cooked(), { meals: { soup: 2 }, allergies: ['milk'] })
  assert.deepEqual((await cooked('2026-09-02')).meals, { pasta: 1 })
}

export async function wrongRequests() {
  const { ask, order } = await open()
  assert.equal((await ask('GET', '/children/lena')).status, 401)
  assert.equal((await ask('GET', '/children/nobody', undefined, as('berg'))).status, 404)
  assert.equal((await ask('GET', `/kitchen?day=${DAY}`, undefined, as('berg'))).status, 401)
  assert.equal((await ask('POST', '/children/lena/payments', { cents: 100 }, as('berg'))).status, 401)
  assert.equal((await order('berg', 'lena', { meal: 'caviar' })).status, 400)
}

export async function afterARestart() {
  const first = await open()
  await first.pay('lena', 1000)
  await first.order('berg', 'lena')
  await first.stop()
  const { left, cooked } = await open(first.folder)
  assert.equal(await left('berg', 'lena'), 750)
  assert.deepEqual((await cooked()).meals, { soup: 1 })
}
