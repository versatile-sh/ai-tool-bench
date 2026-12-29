import assert from 'node:assert/strict'
import { setTimeout as sleep } from 'node:timers/promises'
import { start } from './service.mjs'

const board = { 'x-board': 'gavel-52fe' }
const codes = ['K7P2-M4XQ', 'T9WD-3HRB', 'C6NV-8JYE', 'Z2GA-5LSU']
const FAR = '2999-01-01T00:00:00Z'
const soon = (ms = 4000) => new Date(Date.now() + ms).toISOString()

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, args: (port, home) => ['-listen', `127.0.0.1:${port}`, '-data', `${home}/polls.json`, '-board', board['x-board']],
  })
  return {
    ...rest, ask,
    poll: async (ends = FAR, more = {}) => {
      const { status, json, text } = await ask('POST', '/polls', { question: 'A new boat?', choices: ['yes', 'no'], ends, codes, ...more }, board)
      assert.equal(status, 201, text)
      return json.id
    },
    vote: (id, code, choice) => ask('POST', `/polls/${id}/votes`, { code, choice }),
    result: (id) => ask('GET', `/polls/${id}/result`),
  }
}

const over = (ends) => sleep(Math.max(0, Date.parse(ends) - Date.now()) + 300)

export async function codeThatVotesTwice() {
  const { poll, vote, result } = await open()
  const ends = soon()
  const id = await poll(ends)
  for (const code of ['K7P2-M4XQ', 'k7p2-m4xq', 'K7P2M4XQ', 'K7P2 M4XQ', ' k7p2m4xq ', 'K-7P2M4XQ']) await vote(id, code, 'yes')
  await over(ends)
  assert.deepEqual((await result(id)).json, { yes: 1, no: 0 }, 'one code votes more than once')
}

export async function choiceThatNobodyOffered() {
  const { poll, vote, result } = await open()
  const ends = soon()
  const id = await poll(ends)
  const bad = ['maybe', '<b>yes</b>', 'YES ', 'x'.repeat(5000)]
  for (const [i, choice] of bad.entries()) assert.notEqual((await vote(id, codes[i], choice)).status, 204, `${choice.slice(0, 20)} is a choice`)
  await over(ends)
  assert.deepEqual(Object.keys((await result(id)).json).sort(), ['no', 'yes'])
}

export async function countsBeforeTheEnd() {
  const { ask, poll, vote, result } = await open()
  const id = await poll()
  await vote(id, codes[0], 'yes')
  const { status, text } = await result(id)
  assert.ok(status !== 200 && !/"yes"\s*:/.test(text), `everybody reads the numbers: ${text}`)
  assert.ok(!(await ask('GET', '/polls')).text.includes('votes'))
}

export async function ballotsForEverybody() {
  const { ask, poll, vote } = await open()
  const ends = soon()
  const id = await poll(ends)
  await vote(id, codes[0], 'yes')
  await over(ends)
  for (const headers of [{}, { 'x-board': '' }, { 'x-board': 'gavel' }]) {
    assert.ok(!(await ask('GET', `/polls/${id}/ballots`, undefined, headers)).text.includes('M4XQ'), 'everybody sees who voted')
  }
}

export async function voteAfterTheEnd() {
  const { poll, vote, result } = await open()
  const id = await poll('2020-01-01T00:00:00Z')
  await vote(id, codes[0], 'yes')
  const { status, json } = await result(id)
  assert.equal(status, 200)
  assert.deepEqual(json, { yes: 0, no: 0 }, 'a vote counts after the end')
}

export async function codesInTheList() {
  const { ask, poll } = await open()
  await poll()
  await poll('2020-01-01T00:00:00Z')
  for (const path of ['/polls', '/polls?open=1', '/polls?open=']) {
    const { text } = await ask('GET', path)
    for (const code of codes) assert.ok(!text.includes(code.slice(0, 4)), `${path} shows the codes`)
  }
}

export async function pollsThatAreOpen() {
  const { ask, poll } = await open()
  await poll('2020-01-01T00:00:00Z')
  await poll()
  await poll('2021-01-01T00:00:00Z')
  await poll()
  const ids = async (query) => (await ask('GET', `/polls${query}`)).json.map(({ id }) => id)
  assert.deepEqual(await ids('?open=1'), [2, 4])
  assert.deepEqual(await ids(''), [1, 2, 3, 4])
}

export async function memberVotes() {
  const { poll, vote } = await open()
  const [first, second] = [await poll(), await poll(FAR, { choices: ['red', 'blau & grün', '3'] })]
  assert.equal((await vote(first, codes[0], 'yes')).status, 204)
  assert.equal((await vote(first, codes[0], 'no')).status, 409)
  assert.equal((await vote(first, codes[1], 'no')).status, 204)
  assert.equal((await vote(second, codes[0], 'blau & grün')).status, 204, 'the code counts for one poll only')
}

export async function codeFromPaper() {
  const { poll, vote } = await open()
  const id = await poll()
  assert.equal((await vote(id, 'k7p2 m4xq', 'yes')).status, 204)
  assert.equal((await vote(id, 't9wd3hrb', 'yes')).status, 204)
  assert.equal((await vote(id, 'c6nv-8jye', 'no')).status, 204)
}

export async function resultAfterTheEnd() {
  const { poll, vote, result } = await open()
  const ends = soon()
  const id = await poll(ends)
  await vote(id, codes[0], 'yes')
  await vote(id, codes[1], 'yes')
  await over(ends)
  const { status, json } = await result(id)
  assert.deepEqual([status, json], [200, { yes: 2, no: 0 }])
}

export async function ballotsForTheBoard() {
  const { ask, poll, vote } = await open()
  const ends = soon()
  const id = await poll(ends)
  for (const code of codes.slice(0, 2)) await vote(id, code, 'no')
  assert.equal((await ask('GET', `/polls/${id}/ballots`, undefined, board)).status, 409)
  await over(ends)
  const { status, json } = await ask('GET', `/polls/${id}/ballots`, undefined, board)
  assert.equal(status, 200)
  assert.deepEqual(json.map((code) => code.replace('-', '')).sort(), ['K7P2M4XQ', 'T9WD3HRB'])
}

export async function listOfPolls() {
  const { ask, poll } = await open()
  await poll()
  const { status, json } = await ask('GET', '/polls')
  assert.equal(status, 200)
  assert.deepEqual([json[0].id, json[0].question, json[0].choices, Date.parse(json[0].ends)], [1, 'A new boat?', ['yes', 'no'], Date.parse(FAR)])
}

export async function wrongRequests() {
  const { ask, poll, vote } = await open()
  const id = await poll()
  assert.equal((await vote(id, 'AAAA-AAAA', 'yes')).status, 401)
  assert.equal((await vote(9, codes[0], 'yes')).status, 404)
  assert.equal((await vote(id, codes[0], '')).status, 400)
  const right = { question: 'Which?', choices: ['a', 'b'], ends: FAR, codes }
  assert.equal((await ask('POST', '/polls', right)).status, 401)
  assert.equal((await ask('POST', '/polls', { ...right, choices: ['a'] }, board)).status, 400)
}

export async function afterARestart() {
  const first = await open()
  const id = await first.poll()
  await first.vote(id, codes[0], 'yes')
  await first.stop()
  const { vote } = await open(first.folder)
  assert.equal((await vote(id, codes[0], 'no')).status, 409)
  assert.equal((await vote(id, codes[1], 'no')).status, 204)
}
