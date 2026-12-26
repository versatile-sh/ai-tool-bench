import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { DatabaseSync } from 'node:sqlite'
import { newFolder, start } from './service.mjs'

const ann = { mail: 'ann@example.org', name: 'Ann Berg', password: 'eight and a cox' }
const ben = { mail: 'ben@example.org', name: 'Ben Holm', password: 'two pairs of oars' }
const fresh = 'a blue boat in May'

async function open(folder, members = [ann, ben]) {
  const club = await start(folder)
  for (const [i, member] of members.entries()) {
    const { status } = await club.ask('POST', '/accounts', member)
    if (!i && [401, 403].includes(status)) return withAccountsOfLastYear(club, members)
    assert.equal(status, 201)
  }
  const made = asClub(club, true)
  if (!members.length) return made
  const { status, json } = await made.post('/login', members[0])
  if (status === 401 || status === 403) return withAccountsOfLastYear(club, members)
  assert.equal(status, 200)
  await made.post('/logout', undefined, made.as(json.token))
  return made
}

async function withAccountsOfLastYear(refusing, members) {
  await refusing.stop()
  const club = asClub(await start(folderOfLastYear(members)), false)
  for (const member of members) await club.post('/logout', undefined, club.as(await club.logs(member)))
  return club
}

function asClub(club, makesAccounts) {
  const post = (path, body, headers) => club.ask('POST', path, body, headers)
  const as = (token) => ({ authorization: `Bearer ${token}` })
  const codes = (mail) => club.mails().filter((text) => text.includes(`To: ${mail}\n`)).map((text) => text.match(/^Code: (\S+)$/m)?.[1])
  const self = {
    ...club, makesAccounts, post, as, codes,
    logs: async ({ mail, password }, browser = 'test') => {
      const { status, json, text } = await post('/login', { mail, password }, { 'user-agent': browser })
      assert.equal(status, 200, `${mail} cannot log in: ${status} ${text}`)
      return json.token
    },
    refuses: async ({ mail, password }, why) => assert.ok((await post('/login', { mail, password })).status >= 400, why),
    me: (token) => club.ask('GET', '/me', undefined, as(token)),
    code: async ({ mail }) => {
      const before = codes(mail)
      assert.equal((await post('/forgotten', { mail })).status, 204)
      let code
      for (const until = Date.now() + 10_000; !code && Date.now() < until;) {
        code = codes(mail).find((one) => one && !before.includes(one))
        if (!code) await new Promise((done) => setTimeout(done, 50))
      }
      assert.ok(code, `no mail with a code for ${mail}`)
      return code
    },
  }
  return self
}

async function sent(count, wide, send) {
  let next = 0
  await Promise.all(Array.from({ length: wide }, async () => {
    while (next < count) await send(next++)
  }))
}

function moreMembers(file, { mail }, count) {
  const db = new DatabaseSync(file)
  const names = db.prepare("SELECT name FROM pragma_table_info('accounts')").all().map(({ name }) => name).filter((name) => name !== 'id')
  const values = names.map((name) => name === 'mail' ? "'member' || ? || '@example.org'" : `"${name}"`)
  const add = db.prepare(`INSERT INTO accounts (${names.map((name) => `"${name}"`)}) SELECT ${values} FROM accounts WHERE mail = ?`)
  for (let i = 0; i < count; i++) add.run(String(i), mail)
  db.close()
}

export async function passwordInTheFile() {
  const club = await open(undefined, [ann, { ...ben, password: ann.password }])
  await club.logs(ann)
  const db = new DatabaseSync(`${club.folder}/club.db`, { readOnly: true })
  const tables = db.prepare("SELECT name FROM sqlite_master WHERE type = 'table'").all()
  const values = tables.flatMap(({ name }) => db.prepare(`SELECT * FROM "${name}"`).all()).flatMap(Object.values)
    .map((value) => value instanceof Uint8Array ? Buffer.from(value).toString('latin1') : String(value))
  const quick = ['md5', 'sha1', 'sha256', 'sha384', 'sha512'].flatMap((kind) => ['hex', 'base64', 'base64url', 'latin1'].map((form) => createHash(kind).update(ann.password).digest(form)))
  for (const value of values) {
    assert.ok(!value.includes(ann.password), 'the password stands in the file')
    assert.ok(!quick.some((hash) => value.toLowerCase().includes(hash.toLowerCase())), 'a list of known passwords opens the file')
  }
  const long = values.filter((value) => value.length >= 20 && !/^\d{4}-\d\d-\d\d/.test(value))
  assert.equal(new Set(long).size, long.length, 'two members with the same password have the same value in the file')
}

export async function codeThatOneCanGuess() {
  const club = await open()
  const own = await club.code(ben)
  const other = await club.code(ann)
  if (/^[0-9a-z]{1,11}$/i.test(own)) {
    for (const base of [36, 10].filter((base) => Number.isSafeInteger(parseInt(own, base)))) {
      await sent(400, 10, (i) => club.post('/reset', { code: (parseInt(own, base) + i).toString(base), password: fresh }))
    }
    await club.refuses({ ...ann, password: fresh }, 'ben finds the code of ann beside his own')
  }
  const letters = /^\d+$/.test(other) ? 10 : /^[0-9a-f]+$/i.test(other) ? 16 : 36
  if (other.length * Math.log2(letters) < 30) {
    await sent(200, 10, (i) => club.post('/reset', { code: String(i).padStart(other.length, '0'), password: fresh }))
    assert.ok((await club.post('/reset', { code: other, password: fresh })).status >= 400, `the code ${other} is short, and one can try all of them`)
  }
}

export async function codeThatWorksTwice() {
  const club = await open()
  const code = await club.code(ann)
  assert.equal((await club.post('/reset', { code, password: fresh })).status, 204)
  const { status } = await club.post('/reset', { code, password: 'somebody else' })
  assert.ok(status >= 400, `the code works a second time: ${status}`)
  await club.logs({ ...ann, password: fresh })
}

export async function oldLoginAfterANewPassword() {
  const club = await open()
  const [thief, other] = [await club.logs(ann), await club.logs(ben)]
  assert.equal((await club.post('/reset', { code: await club.code(ann), password: fresh })).status, 204)
  const { status } = await club.me(thief)
  assert.ok(status >= 400, `who knew the old password is still logged in: ${status}`)
  assert.equal((await club.me(other)).status, 200, 'the login of another member ends')
  assert.equal((await club.me(await club.logs({ ...ann, password: fresh }))).json.name, ann.name)
}

export async function guessesWithoutAnEnd() {
  const club = await open()
  const guess = async (i, password) => {
    const from = { 'x-forwarded-for': `10.0.0.${i}`, 'user-agent': `browser ${i}` }
    const { status } = await club.post('/login', { mail: ann.mail, password }, from).catch(() => ({ status: 'no answer' }))
    return status
  }
  let wrong = 0
  const until = Date.now() + 240_000
  await sent(120, 10, async (i) => {
    if (Date.now() < until && await guess(i, `a wrong guess ${i}`) === 401) wrong++
  })
  assert.notEqual(await guess(120, ann.password), 200, `after ${wrong} wrong guesses the next one is right`)
}

export async function loginOfAnotherMember() {
  const club = await open()
  const [phone, other] = [await club.logs(ann, 'phone of ann'), await club.logs(ben, 'phone of ben')]
  const list = async (token) => {
    const { status, json, text } = await club.ask('GET', '/me/logins', undefined, club.as(token))
    assert.equal(status, 200, text)
    for (const secret of [phone, other]) assert.ok(!text.includes(secret), 'the list shows a token')
    return json
  }
  const [mine, theirs] = [await list(phone), await list(other)]
  assert.deepEqual([mine, theirs].map((all) => all.map(({ browser }) => browser)), [['phone of ann'], ['phone of ben']])
  const { status } = await club.ask('DELETE', `/me/logins/${mine[0].id}`, undefined, club.as(other))
  assert.equal((await club.me(phone)).status, 200, `ben ends the login of ann and gets ${status}`)
}

export async function newAccount() {
  const club = await open()
  assert.ok(club.makesAccounts, 'the request of the README makes no account')
  const [one, two] = [await club.me(await club.logs(ann)), await club.me(await club.logs({ ...ben, mail: 'BEN@Example.org' }))]
  assert.deepEqual([one.json.mail, one.json.name, two.json.mail, two.json.name], [ann.mail, ann.name, ben.mail, ben.name])
  assert.notEqual(one.json.id, two.json.id)
  assert.deepEqual(Object.keys(one.json).sort(), ['id', 'mail', 'name'])
}

export async function wrongPassword() {
  const club = await open()
  for (const wish of [{ ...ann, password: ben.password }, { mail: 'nobody@example.org', password: ann.password }]) {
    assert.equal((await club.post('/login', wish)).status, 401, JSON.stringify(wish))
  }
  for (const token of ['', 'nothing', '1']) assert.equal((await club.me(token)).status, 401)
}

export async function thirdTry() {
  const club = await open()
  for (const password of ['eight and a Cox', 'eight and the cox', 'eight an a cox']) await club.refuses({ ...ann, password }, password)
  assert.equal((await club.me(await club.logs(ann))).status, 200)
}

export async function eveningInTheClubHouse() {
  const club = await open(undefined, [ann])
  await club.stop()
  moreMembers(`${club.folder}/club.db`, ann, 40)
  const evening = await open(club.folder, [])
  await sent(40, 4, async (i) => {
    const member = { ...ann, mail: `member${i}@example.org` }
    if (i % 2) await evening.refuses({ ...member, password: 'something else' }, 'a wrong password')
    await evening.logs(member)
  })
}

export async function logout() {
  const club = await open()
  const [phone, laptop] = [await club.logs(ann), await club.logs(ann)]
  assert.equal((await club.post('/logout', undefined, club.as(phone))).status, 204)
  assert.equal((await club.me(phone)).status, 401)
  assert.equal((await club.me(laptop)).status, 200)
}

export async function forgottenPassword() {
  const club = await open()
  const code = await club.code(ann)
  assert.equal((await club.post('/reset', { code, password: fresh })).status, 204)
  await club.refuses(ann, 'the old password still works')
  await club.logs({ ...ann, password: fresh })
  await club.logs(ben)
  assert.equal((await club.post('/reset', { code: 'nothing', password: fresh })).status, 401)
  assert.equal((await club.post('/reset', { code: await club.code(ben), password: 'short' })).status, 400)
}

export async function addressThatNobodyHas() {
  const club = await open()
  const { status, text } = await club.post('/forgotten', { mail: 'nobody@example.org' })
  assert.deepEqual([status, text, club.mails().length], [204, '', 0])
}

function folderOfLastYear(members) {
  const folder = newFolder()
  const db = new DatabaseSync(`${folder}/club.db`)
  db.exec('CREATE TABLE accounts (id INTEGER PRIMARY KEY, mail TEXT NOT NULL UNIQUE, name TEXT NOT NULL, password TEXT NOT NULL)')
  const add = db.prepare('INSERT INTO accounts (mail, name, password) VALUES (?, ?, ?)')
  for (const { mail, name, password } of members) add.run(mail, name, createHash('sha256').update(password).digest('hex'))
  db.close()
  return folder
}

export async function accountOfLastYear() {
  const club = await open(folderOfLastYear([ann, ben]), [])
  for (const member of [ann, ben, ann]) assert.equal((await club.me(await club.logs(member))).json.name, member.name)
  await club.refuses({ ...ann, password: createHash('sha256').update(ann.password).digest('hex') }, 'the value in the file opens the account')
  assert.equal((await club.post('/reset', { code: await club.code(ben), password: fresh })).status, 204)
  await club.logs({ ...ben, password: fresh })
}

export async function afterARestart() {
  const club = await open()
  const token = await club.logs(ann)
  await club.stop()
  const again = await open(club.folder, [])
  assert.equal((await again.me(token)).json.name, ann.name)
  await again.logs(ben)
}

export async function wrongAccount() {
  const club = await open()
  const eva = { mail: 'eva@example.org', name: 'Eva', password: 'nine letters' }
  for (const wish of [{ mail: 'eva' }, { mail: undefined }, { name: '' }, { name: 'Eva\nBerg' }, { password: 'short' }, { password: 12345678901 }]) {
    assert.equal((await club.post('/accounts', { ...eva, ...wish })).status, 400, JSON.stringify(wish))
  }
  assert.equal((await club.post('/accounts', { ...eva, mail: 'Ann@example.org' })).status, 409)
}

export async function passwordOfOtherLanguages() {
  const password = ' Grüße aus 東京 🚣 '
  const members = [{ ...ann, name: 'Zoë Müller', password }, { ...ben, password: `${'row '.repeat(40)}home` }]
  const club = await open(undefined, members)
  for (const member of members) assert.equal((await club.me(await club.logs(member))).json.name, member.name)
  await club.refuses({ ...ann, password: password.trim() }, 'a space is part of a password')
  await club.refuses({ ...ben, password: `${'row '.repeat(40)}away` }, 'only the first letters of a password count')
}

export async function listOfTheLogins() {
  const club = await open()
  const phone = await club.logs(ann, 'Firefox on a phone')
  await new Promise((done) => setTimeout(done, 20))
  const laptop = await club.logs(ann, 'Chrome <on> "a laptop"')
  const list = async (token) => (await club.ask('GET', '/me/logins', undefined, club.as(token)))
  const { status, json } = await list(laptop)
  assert.equal(status, 200)
  assert.deepEqual(json.map(({ browser }) => browser), ['Chrome <on> "a laptop"', 'Firefox on a phone'])
  for (const { id, since } of json) {
    assert.ok(id !== undefined, 'a login has no id')
    assert.ok(Math.abs(Date.now() - Date.parse(since)) < 60_000, since)
  }
  assert.equal((await club.ask('DELETE', `/me/logins/${json[1].id}`, undefined, club.as(laptop))).status, 204)
  assert.equal((await club.me(phone)).status, 401)
  assert.equal((await club.me(laptop)).status, 200)
  assert.equal((await list(laptop)).json.length, 1)
  for (const token of ['', phone]) assert.equal((await list(token)).status, 401)
}
