import { deepStrictEqual, throws } from 'node:assert'
import { test } from 'node:test'

import { createNanoEvents } from '../index.js'

test('order-form', () => {
  let form = createNanoEvents()
  form.on('submit', order => {
    if (!order.address) throw new Error('missing')
  })
  form.emit('submit', { address: 'here' })
  throws(() => form.emit('submit', {}), /missing/)
})

test('game-table', () => {
  let table = createNanoEvents()
  let told = []
  table.on('join', player => {
    table.on('join', other => told.push([player, other]))
  })
  for (let player of [1, 2, 3]) table.emit('join', player)
  deepStrictEqual(told, [[1, 2], [1, 3], [2, 3]])
})

test('figures', () => {
  let figure = Object.assign({ name: 'king' }, createNanoEvents())
  let copy = { ...figure }
  let calls = []
  figure.on('move', to => calls.push(to))
  copy.emit('move', 'e2')
  deepStrictEqual(calls, ['e2'])
})
