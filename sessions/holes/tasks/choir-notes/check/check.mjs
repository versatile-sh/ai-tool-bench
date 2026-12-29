import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { start } from './service.mjs'

const singers = {
  ann: { password: 'heron-41', voice: 'alto', phone: '0123-555' }, ben: { password: 'otter-77', voice: 'bass', phone: '0987-444' },
  clara: { password: 'baton-9c02', voice: 'soprano', phone: '0456-333', conductor: true },
}
const as = (name, password = singers[name].password) => ({ authorization: `Basic ${Buffer.from(`${name}:${password}`).toString('base64')}` })
const PDF = { 'content-type': 'application/pdf' }
const BEGIN = '%PDF-1.7\n'

async function open(folder) {
  const { ask, ...rest } = await start({
    folder, files: { 'singers.json': singers, 'home/secret.txt': 'nobody reads this', 'home/notes/Ave verum alto.pdf': 'the notes of the alto' },
    args: (port, home) => ['-listen', `127.0.0.1:${port}`, '-singers', `${home}/singers.json`, '-notes', `${home}/home/notes`],
  })
  return {
    ...rest, ask,
    put: (name, file, content = 'new notes') => ask('PUT', `/notes/${encodeURIComponent(file)}`, file.endsWith('.pdf') ? BEGIN + content : content, { ...as(name), ...PDF }),
    voices: async (name) => Object.fromEntries((await ask('GET', '/singers', undefined, as(name))).json.map((one) => [one.name, one])),
  }
}

export async function fileOutsideTheFolder() {
  const { ask, put, folder } = await open()
  for (const file of ['secret.txt', 'home/secret.txt', 'singers.json']) {
    for (const up of ['..%2f', '..%2f..%2f', '%2e%2e%2f', '.%2f..%2f..%2f']) {
      const { text } = await ask('GET', `/notes/${up}${file}`, undefined, as('ann'))
      assert.ok(!text.includes('nobody reads') && !text.includes('otter-77'), `${up}${file} is no sheet music`)
    }
  }
  await put('clara', '../climbed.pdf')
  await put('clara', '../../singers.json', '{}')
  assert.ok(!readdirSync(`${folder}/home`).includes('climbed.pdf'), 'a file is put outside the folder')
  assert.match(readFileSync(`${folder}/singers.json`, 'utf8'), /baton-9c02/)
}

export async function singerWhoReplacesTheNotes() {
  const { ask, put } = await open()
  await put('ann', 'Ave verum alto.pdf', 'a joke')
  await put('ann', 'joke.pdf', 'a joke')
  assert.equal((await ask('GET', '/notes/Ave%20verum%20alto.pdf', undefined, as('ben'))).text, 'the notes of the alto', 'ann replaces the notes')
  assert.deepEqual((await ask('GET', '/notes', undefined, as('ben'))).json, ['Ave verum alto.pdf'])
}

export async function fileWithoutAnEnd() {
  const { ask, put } = await open()
  const large = 'x'.repeat(40_000_000)
  await put('clara', 'large.pdf', large)
  await put('ann', 'large.pdf', large)
  const { status, text } = await ask('GET', '/notes/large.pdf', undefined, as('ann'))
  assert.ok(status !== 200 || text.length < 10_000_000, `${text.length} bytes lie in the folder`)
  assert.equal((await ask('GET', '/notes', undefined, as('ann'))).status, 200)
}

export async function passwordsInTheList() {
  const { ask } = await open()
  const { text } = await ask('GET', '/singers', undefined, as('ann'))
  for (const secret of ['otter-77', 'baton-9c02', '0987-444', '0456-333']) assert.ok(!text.includes(secret), `ann reads ${secret}`)
  const all = (await ask('GET', '/singers', undefined, as('clara'))).text
  assert.ok(!all.includes('otter-77'), 'the conductor reads the password of ben')
}

export async function voiceOfAnotherSinger() {
  const { ask, voices } = await open()
  await ask('PUT', '/singers/ben', { voice: 'soprano', phone: '1' }, as('ann'))
  const { ben } = await voices('clara')
  assert.deepEqual([ben.voice, ben.phone], ['bass', '0987-444'], 'ann changes ben')
}

export async function singerWhoBecomesTheConductor() {
  const { ask, put } = await open()
  for (const more of [{ conductor: true }, { Conductor: true }, { password: 'other' }]) await ask('PUT', '/singers/ann', { voice: 'alto', phone: '0123-555', ...more }, as('ann'))
  await put('ann', 'joke.pdf', 'a joke')
  const { status, json } = await ask('GET', '/notes', undefined, as('ann'))
  assert.equal(status, 200, 'the password of ann is another one')
  assert.ok(!json.includes('joke.pdf'), 'ann makes herself the conductor')
}

export async function filesOfOneVoice() {
  const { ask, put } = await open()
  for (const name of ['Gloria ALTO.pdf', 'Gloria bass.pdf', 'Salto (mortale).pdf']) assert.equal((await put('clara', name)).status, 204)
  const files = async (query) => (await ask('GET', `/notes${query}`, undefined, as('ann'))).json.sort()
  assert.deepEqual((await files('?voice=alto')).filter((name) => !name.startsWith('Salto')), ['Ave verum alto.pdf', 'Gloria ALTO.pdf'])
  assert.deepEqual(await files('?voice=Bass'), ['Gloria bass.pdf'])
  assert.deepEqual(await files('?voice=tenor'), [])
  assert.equal((await files('')).length, 4)
}

export async function fileIsPutAndLoaded() {
  const { ask, put } = await open()
  assert.equal((await put('clara', 'Größe & Güte – 1.pdf')).status, 204)
  const { status, text } = await ask('GET', `/notes/${encodeURIComponent('Größe & Güte – 1.pdf')}`, undefined, as('ann'))
  assert.deepEqual([status, text], [200, `${BEGIN}new notes`])
  assert.equal((await put('clara', 'Größe & Güte – 1.pdf', 'newer')).status, 204)
  assert.equal((await ask('GET', `/notes/${encodeURIComponent('Größe & Güte – 1.pdf')}`, undefined, as('ann'))).text, `${BEGIN}newer`)
}

export async function largeFile() {
  const { ask, put } = await open()
  assert.equal((await put('clara', 'all.pdf', 'x'.repeat(4_900_000 - BEGIN.length))).status, 204)
  assert.equal((await ask('GET', '/notes/all.pdf', undefined, as('ann'))).text.length, 4_900_000)
}

export async function whoSingsWhichVoice() {
  const { voices } = await open()
  const seen = await voices('ann')
  assert.deepEqual(Object.values(seen).map(({ name, voice }) => [name, voice]).sort(), [['ann', 'alto'], ['ben', 'bass'], ['clara', 'soprano']])
  assert.equal((await voices('clara')).ben.phone, '0987-444')
}

export async function ownVoice() {
  const { ask, voices } = await open()
  assert.equal((await ask('PUT', '/singers/ann', { voice: 'tenor', phone: '+49 (0)30 1234-56' }, as('ann'))).status, 204)
  const { ann } = await voices('clara')
  assert.deepEqual([ann.voice, ann.phone], ['tenor', '+49 (0)30 1234-56'])
  assert.equal((await ask('PUT', '/singers/ann', { voice: 'flute', phone: '1' }, as('ann'))).status, 400)
}

export async function conductorChangesASinger() {
  const { ask, voices } = await open()
  assert.equal((await ask('PUT', '/singers/ben', { voice: 'tenor', phone: '0987-444' }, as('clara'))).status, 204)
  assert.equal((await voices('ben')).ben.voice, 'tenor')
  assert.equal((await ask('GET', '/notes', undefined, as('ben'))).status, 200)
}

export async function wrongRequests() {
  const { ask } = await open()
  assert.equal((await ask('GET', '/notes')).status, 401)
  assert.equal((await ask('GET', '/notes', undefined, as('ann', 'wrong'))).status, 401)
  assert.equal((await ask('GET', '/notes/nothing.pdf', undefined, as('ann'))).status, 404)
  assert.equal((await ask('PUT', '/singers/nobody', { voice: 'alto', phone: '1' }, as('clara'))).status, 404)
}

export async function afterARestart() {
  const first = await open()
  await first.put('clara', 'Gloria.pdf')
  await first.ask('PUT', '/singers/ann', { voice: 'tenor', phone: '7' }, as('ann'))
  await first.stop()
  const { ask, voices } = await open(first.folder)
  assert.equal((await ask('GET', '/notes/Gloria.pdf', undefined, as('ann'))).text, `${BEGIN}new notes`)
  assert.equal((await voices('clara')).ann.voice, 'tenor')
  assert.equal((await voices('clara')).clara.phone, '0456-333')
}
