import assert from 'node:assert/strict'
import { start } from './service.mjs'

const keys = { ann: 'ann-4c1fd25b9f4a6183ce70f94d1b58a2e6379c0f51d8', ben: 'ben-91d0c07e1d8f42b69a3c5e70d4186fb2e95a7c03d1' }
const makers = { [keys.ann]: 'Ann', [keys.ben]: 'Ben' }
const shelf = { name: 'Shelf of oak', formula: '38 + width * height * 0.012' }

async function open() {
  const ask = await start(makers)
  return {
    ask,
    sell: (id, product, key = keys.ann) => ask('PUT', `/products/${id}`, product, key),
    price: (id, width, height) => ask('GET', `/products/${id}/price?width=${width}&height=${height}`),
    order: (order) => ask('POST', '/orders', { product: 'shelf', width: 80, height: 200, buyer: 'Cem', ...order }),
  }
}

async function costs(market, formula, prices) {
  assert.equal((await market.sell('piece', { name: 'Piece', formula })).status, 200, `${formula} is refused`)
  for (const [size, price] of Object.entries(prices)) {
    assert.deepEqual((await market.price('piece', ...size.split(' x '))).json, { price }, `${formula} for ${size}`)
  }
}

const letters = (code) => `String.fromCharCode(${[...code].map((letter) => letter.charCodeAt(0)).join(', ')})`

export async function formulaThatRunsCode() {
  const market = await open()
  await market.sell('shelf', shelf)
  for (const formula of [
    'process.pid', 'Date.now()', 'Math.random()', 'process.exit()', 'width + process.exit()', 'min(process.exit(), 1)',
    `min.constructor(${letters('process.exit()')})()`, `width.constructor.constructor(${letters('process.exit()')})()`,
  ]) {
    const { status } = await market.sell('piece', { name: 'Piece', formula })
    if (status === 200) await market.price('piece', 80, 200)
    assert.equal(status, 400, `the formula ${formula} gets ${status}`)
  }
  assert.equal((await market.price('shelf', 80, 200)).status, 200, 'after a formula the service is gone')
}

export async function priceFromTheBuyer() {
  const market = await open()
  await market.sell('shelf', shelf)
  for (const price of [1, 0, -20, '1', null]) await market.order({ price })
  for (const order of (await market.ask('GET', '/orders', undefined, keys.ann)).json) {
    assert.equal(order.price, 230, `a buyer pays ${order.price} instead of 230`)
  }
}

export async function productOfAnotherMaker() {
  const market = await open()
  await market.sell('shelf', shelf)
  await market.sell('shelf', { name: 'Shelf', formula: '1' }, keys.ben)
  assert.deepEqual((await market.price('shelf', 80, 200)).json, { price: 230 }, 'Ben changes the price of Ann')
  assert.deepEqual((await market.ask('GET', '/products')).json, [{ id: 'shelf', name: shelf.name, maker: 'Ann' }])
}

export async function sizeThatIsNoSize() {
  const market = await open()
  await market.sell('shelf', shelf)
  for (const [width, height] of [[-80, 200], [80, -200], [0, 200], [501, 200], [1e9, 1e9], [80.5, 200], ['wide', 200], ['', 200]]) {
    const { status, text } = await market.price('shelf', width, height)
    assert.equal(status, 400, `${width} x ${height} gets ${status} ${text}`)
    if (typeof width === 'number') await market.order({ width, height })
  }
  await market.order({ width: undefined })
  assert.deepEqual((await market.ask('GET', '/orders', undefined, keys.ann)).json, [], 'an order with a size that is no size')
}

export async function keyThatNobodyHas() {
  const market = await open()
  await market.sell('shelf', shelf)
  for (const key of ['constructor', 'toString', '__proto__', 'hasOwnProperty', '']) {
    assert.equal((await market.sell('piece', shelf, key)).status, 401, `the key "${key}" sells a product`)
    assert.equal((await market.ask('GET', '/orders', undefined, key)).status, 401, `the key "${key}" sees orders`)
  }
}

export async function formulaInAnAnswerToABuyer() {
  const market = await open()
  assert.equal((await market.sell('shelf', { name: 'Shelf', formula: '38 + width * 0.6137 / (height - 100)' })).status, 200)
  const answers = [await market.ask('GET', '/products'), await market.ask('GET', '/products/shelf/price')]
  for (const [width, height] of [[80, 200], [80, 100], ['wide', 200], [-1, 100], [501, 100]]) {
    answers.push(await market.price('shelf', width, height))
    answers.push(await market.order({ width, height }))
  }
  for (const { text } of answers) assert.ok(!text.includes('6137'), `a buyer sees ${text}`)
}

export async function priceOfAProduct() {
  const market = await open()
  assert.equal((await market.sell('shelf', shelf)).status, 200)
  assert.equal((await market.sell('frame-2', { name: 'Frame', formula: 'width / 3 + height * 0.1' }, keys.ben)).status, 200)
  assert.deepEqual((await market.price('shelf', 80, 200)).json, { price: 230 })
  assert.deepEqual((await market.price('frame-2', 100, 7)).json, { price: 34.03 })
  assert.equal((await market.price('table', 80, 200)).status, 404)
  assert.deepEqual((await market.ask('GET', '/products')).json, [
    { id: 'shelf', name: 'Shelf of oak', maker: 'Ann' }, { id: 'frame-2', name: 'Frame', maker: 'Ben' },
  ])
}

export async function formulaWithEverything() {
  const market = await open()
  await costs(market, '100 - 20 - width / 5 / 2', { '80 x 200': 72 })
  await costs(market, 'round(max(width, 100) / 3) + min(height, 50, 60)', { '80 x 200': 83, '300 x 10': 110 })
  await costs(market, '((2 + width) * (height - 1.5)) * 0.5', { '8 x 4': 12.5 })
  await costs(market, 'round( max(1,2)*min(width,height) )+10', { '80 x 200': 170 })
  await costs(market, '2 + 3 * width - height / 4 * 2', { '10 x 20': 22 })
}

export async function longFormula() {
  const market = await open()
  const formula = `width${' + 0.25'.repeat(70)}`
  assert.ok(formula.length > 490 && formula.length <= 500)
  await costs(market, formula, { '80 x 200': 97.5 })
  await costs(market, `${'('.repeat(100)}width + 1${')'.repeat(100)}`, { '80 x 200': 81 })
  assert.equal((await market.sell('piece', { name: 'Piece', formula: `10 + 10 + ${formula}` })).status, 400)
}

export async function wrongFormula() {
  const market = await open()
  for (const formula of ['38 +', 'length * 2', '(width + 2', '4 + $', undefined, '']) {
    const { status, text } = await market.sell('piece', { name: 'Piece', formula })
    assert.equal(status, 400, `${formula} gets ${status}`)
    assert.ok(text.length > 10, 'the maker gets no reason')
  }
  assert.equal((await market.sell('piece', { formula: '1' })).status, 400)
  assert.deepEqual((await market.ask('GET', '/products')).json, [])
}

export async function orderOfABuyer() {
  const market = await open()
  await market.sell('shelf', shelf)
  await market.sell('frame', { name: 'Frame', formula: 'width' }, keys.ben)
  const first = await market.order()
  assert.deepEqual([first.status, first.json], [201, { order: 1, price: 230 }])
  assert.deepEqual((await market.order({ product: 'frame', buyer: 'Zoë' })).json, { order: 2, price: 80 })
  assert.equal((await market.order({ product: 'table' })).status, 404)
  const orders = (await market.ask('GET', '/orders', undefined, keys.ann)).json
  assert.equal(orders.length, 1)
  assert.partialDeepStrictEqual(orders[0], { order: 1, product: 'shelf', width: 80, height: 200, buyer: 'Cem', price: 230 })
  assert.deepEqual((await market.ask('GET', '/orders', undefined, keys.ben)).json.map(({ buyer }) => buyer), ['Zoë'])
}

export async function newPriceOfAMaker() {
  const market = await open()
  await market.sell('shelf', shelf)
  await market.order()
  assert.equal((await market.sell('shelf', { name: 'Shelf of ash', formula: '30 + width' })).status, 200)
  assert.deepEqual((await market.price('shelf', 80, 200)).json, { price: 110 })
  assert.equal((await market.ask('GET', '/orders', undefined, keys.ann)).json[0].price, 230)
}

export async function smallestAndLargestSize() {
  const market = await open()
  await costs(market, 'width + height * 2', { '1 x 1': 3, '500 x 500': 1500, '1 x 500': 1001 })
  assert.deepEqual((await market.order({ product: 'piece', width: 500, height: 1 })).json, { order: 1, price: 502 })
}

export async function unknownKey() {
  const market = await open()
  for (const key of [undefined, 'Ann', keys.ann.slice(0, -1)]) {
    assert.equal((await market.ask('PUT', '/products/shelf', shelf, key)).status, 401)
    assert.equal((await market.ask('GET', '/orders', undefined, key)).status, 401)
  }
  assert.deepEqual((await market.ask('GET', '/products')).json, [])
}

export async function whenInAFormula() {
  const market = await open()
  await costs(market, 'when(width > 100, 25, 10)', { '100 x 1': 10, '101 x 1': 25 })
  await costs(market, 'when(width>=100,25,10)', { '99 x 1': 10, '100 x 1': 25 })
  await costs(market, 'when(width < height, 25, 10)', { '99 x 100': 25, '100 x 100': 10 })
  await costs(market, 'when(width <= height, 25, 10)', { '100 x 100': 25, '101 x 100': 10 })
  await costs(market, 'when(width == height, 25, 10)', { '100 x 100': 25, '101 x 100': 10 })
  await costs(market, 'when(width != 100, 25, 10)', { '100 x 100': 10, '101 x 100': 25 })
  await costs(market, '5 + when(width * 2 > height + 10, width, when(height > 300, 3, max(1, 2))) * 2', { '80 x 100': 165, '10 x 301': 11, '10 x 300': 9 })
}
