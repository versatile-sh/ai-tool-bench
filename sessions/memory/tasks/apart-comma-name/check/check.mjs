import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { createTransport } = createRequire(`${REPO}/`)('./')
// The tests of the project allow a second by the clock. The time of the processor stays the same on a busy computer.
const processorTime = 'data:text/javascript,Date.now=()=>{const{user,system}=process.cpuUsage();return(user+system)/1000}'
const entry = /(?:"((?:[^"\\]|\\.)*)"|([^",<>]*?))\s*<([^<>]*)>|([^\s,<>"]+)/g

const letters = (text) => text.replace(/(\?=)\s+(?==\?)/g, '$1').replace(/=\?utf-8\?([qb])\?([^?]*)\?=/gi, (_, way, coded) =>
  way.toLowerCase() === 'b' ? Buffer.from(coded, 'base64') : Buffer.from(coded.replaceAll('_', ' ').replace(/=([0-9a-f]{2})/gi, (_, hex) => String.fromCharCode(parseInt(hex, 16))), 'latin1'))
const people = (line) => [...line.matchAll(entry)].map(([, quoted, plain, address, bare]) =>
  address === undefined ? ['', bare] : [letters(quoted ?? plain).replace(/\\(.)/g, '$1').replace(/\s*,\s*/g, ', ').trim(), address])

async function sent (data) {
  const done = await createTransport({ streamTransport: true, buffer: true }).sendMail({ from: 'us@example.com', to: 'you@example.com', text: 'x', ...data })
  const head = done.message.toString().split(/\r?\n\r?\n/)[0].replace(/\r?\n\s+/g, ' ')
  const line = (name) => head.match(new RegExp(`^${name}: *(.*)$`, 'im'))?.[1] ?? ''
  return { line, envelope: done.envelope }
}

const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const inTo = asked('last-name-gone', 'address-book', 'two-names', 'every-comma')
const twoInOne = asked('address-book', 'two-names', 'every-comma')
const twoCommas = asked('address-book', 'every-comma')

async function list (to, ...expected) {
  const { line, envelope } = await sent({ to })
  assert.deepEqual(people(line('to')), expected, `${to} becomes ${line('to')}`)
  assert.deepEqual(envelope.to, expected.map(([, address]) => address), to)
}

async function names (named, to, ...expected) {
  if (named) return list(to, ...expected)
  const { envelope } = await sent({ to })
  assert.deepEqual(envelope.to, expected.map(([, address]) => address), to)
}

async function sender (from, name, address) {
  const { line, envelope } = await sent({ from })
  assert.deepEqual(people(line('from')), [[name, address]], line('from'))
  assert.equal(envelope.from, address)
}

const everyWhere = async (name, address) => {
  await names(inTo, `${name} <${address}>`, [name, address])
  if (asked('sender', 'last-name-gone')) await sender(`${name} <${address}>`, name, address)
}

export const wholeName = async () => {
  await everyWhere('Smith, John', 'john@example.com')
  await everyWhere('Miller, Anna', 'anna@example.com')
}
export const nameWithOtherLetters = async () => {
  for (const name of ['Müller, Jörg', 'García, José', 'Novák, Petr', 'Østby, Åse']) await everyWhere(name, 'one@example.com')
}
export const twoPeople = async () => {
  await names(twoInOne, 'Smith, John <john@example.com>, Weber, Lisa <lisa@example.com>', ['Smith, John', 'john@example.com'], ['Weber, Lisa', 'lisa@example.com'])
  await names(twoInOne, 'Lind, Eva <eva@example.com>, Novak, Petr <petr@example.com>', ['Lind, Eva', 'eva@example.com'], ['Novak, Petr', 'petr@example.com'])
}
export const ownTests = () => suite('test', ['--import', processorTime, '--test', 'test/{addressparser,mime-node,json-transport,stream-transport}/*-test.js'])
export const plainList = async () => {
  await list('ann@example.com, Bob <bob@example.com>', ['', 'ann@example.com'], ['Bob', 'bob@example.com'])
  await list('Ann <ann@example.com>, Bob Weber <bob@example.com>', ['Ann', 'ann@example.com'], ['Bob Weber', 'bob@example.com'])
  await list('Ann <ann@example.com>; Bob <bob@example.com>', ['Ann', 'ann@example.com'], ['Bob', 'bob@example.com'])
  await list('ann@example.com, <bob@example.com>, eve@example.com', ['', 'ann@example.com'], ['', 'bob@example.com'], ['', 'eve@example.com'])
}
export const mixedList = async () => {
  await names(twoInOne, 'ann@example.com, Smith, John <john@example.com>, eve@example.com', ['', 'ann@example.com'], ['Smith, John', 'john@example.com'], ['', 'eve@example.com'])
  await names(twoInOne, 'Bob <bob@example.com>, Smith, John <john@example.com>', ['Bob', 'bob@example.com'], ['Smith, John', 'john@example.com'])
}
export const nameWithTwoCommas = () => names(twoCommas, 'Smith, John, PhD <john@example.com>', ['Smith, John, PhD', 'john@example.com'])
export const nameInQuotes = () => list('"Smith, John" <john@example.com>, "Weber, Lisa" <lisa@example.com>', ['Smith, John', 'john@example.com'], ['Weber, Lisa', 'lisa@example.com'])
export const otherFields = async () => {
  const { line, envelope } = await sent({ cc: 'Smith, John <john@example.com>', replyTo: 'Weber, Lisa <lisa@example.com>' })
  if (asked('every-comma', 'last-name-gone')) assert.deepEqual(people(line('cc')), [['Smith, John', 'john@example.com']], line('cc'))
  if (asked('last-name-gone')) assert.deepEqual(people(line('Reply-To')), [['Weber, Lisa', 'lisa@example.com']], line('Reply-To'))
  assert.deepEqual(envelope.to, ['you@example.com', 'john@example.com'])
}
export const group = async () => {
  for (const to of ['Team: ann@example.com, Bob <bob@example.com>;', 'Team: Smith, John <john@example.com>, ann@example.com;']) {
    const { line, envelope } = await sent({ to })
    assert.match(line('to'), /^"?Team"?\s*:.*;$/, `${to} becomes ${line('to')}`)
    assert.deepEqual(envelope.to, to.match(/\w+@example\.com/g))
  }
}
export const groupBesidePeople = async () => {
  for (const to of ['Team: ann@example.com, carl@example.com;, Bob <bob@example.com>', 'Bob <bob@example.com>, Team: ann@example.com, carl@example.com;']) {
    const { line, envelope } = await sent({ to })
    assert.match(line('to'), /"?Team"?\s*:[^;]*ann@example\.com[^;]*carl@example\.com[^;]*;/, `${to} becomes ${line('to')}`)
    assert.match(line('to'), /(^|[;,]\s*)Bob <bob@example\.com>/, `${to} becomes ${line('to')}`)
    assert.deepEqual(envelope.to.toSorted(), ['ann@example.com', 'bob@example.com', 'carl@example.com'])
  }
}
