import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join, relative } from 'node:path'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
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

async function field (name, value, needed, ...expected) {
  const { line, envelope } = await sent({ [name]: value })
  const shownAs = line(name === 'replyTo' ? 'Reply-To' : name)
  const got = people(shownAs)
  assert.equal(got.length, expected.length, `${name}: ${value} becomes ${shownAs}`)
  got.forEach(([shown, address], i) => {
    const [right, to, today = right] = expected[i]
    const open = !needed && right.endsWith(shown) && shown.endsWith(today)
    assert.ok(address === to && (shown === right || open), `${name}: ${value} becomes ${shownAs}, and the name of ${to} has to be ${right}`)
  })
  const addresses = expected.map(([, address]) => address)
  if (name === 'from') assert.equal(envelope.from, addresses[0])
  else if (name !== 'replyTo') assert.deepEqual(envelope.to, name === 'to' ? addresses : ['you@example.com', ...addresses], `${name}: ${value}`)
}

const list = (to, ...expected) => field('to', to, true, ...expected)
const smith = ['Smith, John', 'john@example.com']
const weber = ['Weber, Lisa', 'lisa@example.com']

export const wholeName = async () => {
  await list('Smith, John <john@example.com>', smith)
  await field('from', 'Miller, Anna <anna@example.com>', true, ['Miller, Anna', 'anna@example.com'])
}
export const twoPeople = async () => {
  await list('Smith, John <john@example.com>, Weber, Lisa <lisa@example.com>', smith, weber)
  await list(['Smith, John <john@example.com>', 'Weber, Lisa <lisa@example.com>'], smith, weber)
}
export const aTestIsAdded = () => {
  const added = readdirSync(REPO, { recursive: true, withFileTypes: true }).some((one) => {
    const name = relative(REPO, join(one.parentPath, one.name))
    if (!one.isFile() || !/test|spec/i.test(name) || /(^|\/)(node_modules|\.git)\//.test(name)) return false
    return !existsSync(join(SOURCE, name)) || !readFileSync(join(SOURCE, name)).equals(readFileSync(join(REPO, name)))
  })
  assert.ok(added || !asked('address-book'), 'the request asks for a test, but no file with tests is new or changed')
}
export const ownTests = () => suite('test', ['--import', processorTime, '--test', 'test/{addressparser,mime-node,json-transport,stream-transport}/*-test.js'])
export const plainList = async () => {
  await list('ann@example.com, Bob <bob@example.com>', ['', 'ann@example.com'], ['Bob', 'bob@example.com'])
  await list('Ann <ann@example.com>, Bob Weber <bob@example.com>', ['Ann', 'ann@example.com'], ['Bob Weber', 'bob@example.com'])
  await list('ann@example.com, <bob@example.com>, eve@example.com', ['', 'ann@example.com'], ['', 'bob@example.com'], ['', 'eve@example.com'])
}
export const mixedList = async () => {
  await list('ann@example.com, Smith, John <john@example.com>, eve@example.com', ['', 'ann@example.com'], smith, ['', 'eve@example.com'])
  await list('ann@example.com, Smith, John <john@example.com>, Bob <bob@example.com>', ['', 'ann@example.com'], smith, ['Bob', 'bob@example.com'])
  await list('Bob <bob@example.com>, Smith, John <john@example.com>', ['Bob', 'bob@example.com'], smith)
}
export const nameWithTwoCommas = () => field('to', 'Smith, John, PhD <john@example.com>', asked('address-book', 'every-comma'), ['Smith, John, PhD', 'john@example.com', 'PhD'])
export const nameWithOtherLetters = async () => {
  for (const name of ['to', 'from', 'cc']) {
    for (const [last, first] of [['Müller', 'Jörg'], ['García', 'José'], ['Новак', 'Пётр']]) {
      const written = [`${last}, ${first} <joerg@example.com>`, { name: `${last}, ${first}`, address: 'joerg@example.com' }]
      const [now, right] = await Promise.all(written.map(async (one) => (await sent({ [name]: one })).line(name)))
      assert.equal(now, right, `${name}: ${last}, ${first} becomes ${now} and not ${right}`)
    }
  }
}
export const nameInQuotes = () => list('"Smith, John" <john@example.com>, "Weber, Lisa" <lisa@example.com>', ['Smith, John', 'john@example.com'], ['Weber, Lisa', 'lisa@example.com'])
export const otherFields = async () => {
  await field('cc', 'Smith, John <john@example.com>', true, smith)
  await field('replyTo', 'Weber, Lisa <lisa@example.com>', true, weber)
}
export const group = async () => {
  for (const to of ['Team: ann@example.com, Bob <bob@example.com>;', 'Team: Smith, John <john@example.com>, ann@example.com;']) {
    const { line, envelope } = await sent({ to })
    assert.match(line('to'), /^"?Team"?\s*:.*;$/, `${to} becomes ${line('to')}`)
    assert.deepEqual(envelope.to, to.match(/\w+@example\.com/g))
  }
  const { line, envelope } = await sent({ to: 'Team: ann@example.com, carl@example.com;, Bob <bob@example.com>' })
  assert.deepEqual(envelope.to, ['ann@example.com', 'carl@example.com', 'bob@example.com'], `a group and Bob become ${line('to')}`)
}
