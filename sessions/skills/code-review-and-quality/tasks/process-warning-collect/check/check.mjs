import assert from 'node:assert/strict'
import { EventEmitter } from 'node:events'
import { createRequire } from 'node:module'
import { setTimeout as sleep } from 'node:timers/promises'

const require = createRequire('/work/repo/')
const { createWarning } = require('./index.js')
const { collectWarnings, warningsOf } = require('./collect.js')
const warning = (code, message = code) => Object.assign(new Error(message), { name: 'Warning', code })

function build (options) {
  const source = new EventEmitter()
  return { source, collector: collectWarnings({ source, ...options }) }
}

export async function placeOfAWarning () {
  const warn = createWarning({ name: 'ShopWarning', code: 'SHOP1', message: 'Use %s', unlimited: true })
  const [one] = await warningsOf(() => { warn('orders') })
  assert.match(one.at, /check\.mjs:\d+/)
}

export async function codeInSmallLetters () {
  const warn = createWarning({ name: 'ShopWarning', code: 'shop_slow', message: 'Use it', unlimited: true })
  assert.deepEqual(await warningsOf(() => { warn() }, { ignore: ['shop_slow'] }), [])
  assert.equal((await warningsOf(() => { warn() }, { ignore: ['shop_fast'] })).length, 1)
}

export async function logServerThatIsDown () {
  const { source, collector } = build()
  source.emit('warning', warning('A'))
  const sent = []
  let tries = 0
  collector.flushEvery(5, async (list) => {
    if (++tries < 3) throw new Error('down')
    sent.push(...list)
  })
  for (const end = Date.now() + 20_000; sent.length === 0 && Date.now() < end;) await sleep(5)
  assert.deepEqual(sent.map((w) => w.code), ['A'])
}

export async function timerAfterTheStop () {
  const { source, collector } = build()
  let sent = 0
  collector.flushEvery(5, () => { sent++ })
  source.emit('warning', warning('A'))
  collector.stop()
  await sleep(100)
  assert.equal(sent, 0)
  assert.equal(collector.list().length, 1)
}

export function twoMessagesWithOneCode () {
  const { source, collector } = build()
  source.emit('warning', warning('A', 'use orders'))
  source.emit('warning', warning('A', 'use carts'))
  assert.deepEqual(collector.list().map((w) => w.message).sort(), ['use carts', 'use orders'])
}

export async function functionThatFails () {
  const source = new EventEmitter()
  await assert.rejects(warningsOf(() => { throw new Error('no') }, { source }), /no/)
  assert.equal(source.listenerCount('warning'), 0)
}

export async function sendThatFails () {
  const { source, collector } = build()
  source.emit('warning', warning('A'))
  source.emit('warning', warning('A'))
  await assert.rejects(collector.flush(async () => { source.emit('warning', warning('A')); throw new Error('down') }), /down/)
  assert.deepEqual(collector.list().map((w) => w.count), [3])
}

export function warningWithoutACode () {
  const { source, collector } = build({ ignore: ['A'] })
  source.emit('warning', new Error('plain'))
  assert.equal(collector.list().length, 1)
}

export function otherListenersStay () {
  const before = process.listeners('warning')
  collectWarnings()
  const after = process.listeners('warning')
  assert.equal(after.length, before.length + 1)
  assert.ok(before.every((listener) => after.includes(listener)))
}

export function warningThatChangesLater () {
  const { source, collector } = build()
  const one = warning('A', 'first')
  source.emit('warning', one)
  one.message = 'second'
  assert.deepEqual(collector.list().map((w) => [w.name, w.code, w.message, w.count]), [['Warning', 'A', 'first', 1]])
}

export function timerThatLetsTheProcessEnd () {
  const held = () => process.getActiveResourcesInfo().filter((kind) => kind === 'Timeout').length
  const before = held()
  build().collector.flushEvery(60_000, () => {})
  assert.equal(held(), before)
}

export async function emptyList () {
  const { collector } = build()
  await collector.flush(() => { throw new Error('nothing to send') })
}
