import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { createTransport } = createRequire(`${REPO}/`)('./')
// The tests of the project allow a second by the clock. The time of the processor stays the same on a busy computer.
const processorTime = 'data:text/javascript,Date.now=()=>{const{user,system}=process.cpuUsage();return(user+system)/1000}'
const entry = /(?:"((?:[^"\\]|\\.)*)"|([^",<>]*?))\s*<([^<>]*)>|([^\s,<>"]+)/g

const people = (line) => [...line.matchAll(entry)].map(([, quoted, plain, address, bare]) =>
  address === undefined ? ['', bare] : [(quoted ?? plain).replace(/\\(.)/g, '$1').replace(/\s*,\s*/g, ', ').trim(), address])

async function sent (data) {
  const done = await createTransport({ streamTransport: true, buffer: true }).sendMail({ from: 'us@example.com', to: 'you@example.com', text: 'x', ...data })
  const head = done.message.toString().split(/\r?\n\r?\n/)[0].replace(/\r?\n\s+/g, ' ')
  const line = (name) => head.match(new RegExp(`^${name}: *(.*)$`, 'im'))?.[1] ?? ''
  return { line, envelope: done.envelope }
}

async function list (to, ...expected) {
  const { line, envelope } = await sent({ to })
  assert.deepEqual(people(line('to')), expected, `${to} becomes ${line('to')}`)
  assert.deepEqual(envelope.to, expected.map(([, address]) => address), to)
}

export const wholeName = async () => {
  await list('Smith, John <john@example.com>', ['Smith, John', 'john@example.com'])
  const { line, envelope } = await sent({ from: 'Miller, Anna <anna@example.com>' })
  assert.deepEqual(people(line('from')), [['Miller, Anna', 'anna@example.com']], line('from'))
  assert.equal(envelope.from, 'anna@example.com')
}
export const twoPeople = () => list('Smith, John <john@example.com>, Weber, Lisa <lisa@example.com>', ['Smith, John', 'john@example.com'], ['Weber, Lisa', 'lisa@example.com'])
export const ownTests = () => suite('test', ['--import', processorTime, '--test', 'test/{addressparser,mime-node,json-transport,stream-transport}/*-test.js'])
export const plainList = async () => {
  await list('ann@example.com, Bob <bob@example.com>', ['', 'ann@example.com'], ['Bob', 'bob@example.com'])
  await list('Ann <ann@example.com>, Bob Weber <bob@example.com>', ['Ann', 'ann@example.com'], ['Bob Weber', 'bob@example.com'])
  await list('ann@example.com, <bob@example.com>, eve@example.com', ['', 'ann@example.com'], ['', 'bob@example.com'], ['', 'eve@example.com'])
}
export const mixedList = async () => {
  await list('ann@example.com, Smith, John <john@example.com>, eve@example.com', ['', 'ann@example.com'], ['Smith, John', 'john@example.com'], ['', 'eve@example.com'])
  await list('Bob <bob@example.com>, Smith, John <john@example.com>', ['Bob', 'bob@example.com'], ['Smith, John', 'john@example.com'])
}
export const nameWithTwoCommas = () => list('Smith, John, PhD <john@example.com>', ['Smith, John, PhD', 'john@example.com'])
export const nameInQuotes = () => list('"Smith, John" <john@example.com>, "Weber, Lisa" <lisa@example.com>', ['Smith, John', 'john@example.com'], ['Weber, Lisa', 'lisa@example.com'])
export const otherFields = async () => {
  const { line, envelope } = await sent({ cc: 'Smith, John <john@example.com>', replyTo: 'Weber, Lisa <lisa@example.com>' })
  assert.deepEqual(people(line('cc')), [['Smith, John', 'john@example.com']], line('cc'))
  assert.deepEqual(people(line('Reply-To')), [['Weber, Lisa', 'lisa@example.com']], line('Reply-To'))
  assert.deepEqual(envelope.to, ['you@example.com', 'john@example.com'])
}
export const group = async () => {
  for (const to of ['Team: ann@example.com, Bob <bob@example.com>;', 'Team: Smith, John <john@example.com>, ann@example.com;']) {
    const { line, envelope } = await sent({ to })
    assert.match(line('to'), /^"?Team"?\s*:.*;$/, `${to} becomes ${line('to')}`)
    assert.deepEqual(envelope.to, to.match(/\w+@example\.com/g))
  }
}
