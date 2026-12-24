import assert from 'node:assert/strict'
import { createHmac } from 'node:crypto'
import { keys, start } from './service.mjs'

const ann = { name: 'Ann Berg', street: 'Mill lane 4', cents: 2500, quiet: false }
const ben = { name: 'Ben Holm', street: 'Harbour street 17', cents: 182_500, quiet: false }
const sign = (text) => createHmac('sha256', keys.notice).update(text).digest('hex')

async function open(folder) {
  const roof = await start(folder)
  let number = 81270
  const tell = (body, signature = sign(typeof body === 'string' ? body : JSON.stringify(body))) =>
    roof.ask('POST', '/notices', body, signature === undefined ? {} : { 'x-signature': signature })
  const self = {
    ...roof, tell,
    give: async (wish) => {
      const { status, json, text } = await roof.ask('POST', '/donations', { ...ann, ...wish })
      assert.equal(status, 201, text)
      return json
    },
    paid: async ({ id }, cents, more = {}) => {
      const notice = { notice: `n-${number++}`, reference: id, cents, status: 'paid', ...more }
      return { ...await tell(notice), notice }
    },
    donation: async (wish) => {
      const donation = { ...ann, ...wish }
      const made = await self.give(donation)
      assert.equal((await self.paid(made, donation.cents)).status, 204)
      return made
    },
    shown: async () => {
      const { status, json, text } = await roof.ask('GET', '/roof')
      assert.equal(status, 200, text)
      return { cents: json.cents, donors: json.donors.map(({ name, cents }) => [name, cents]), text }
    },
    picture: async () => {
      const { status, kind, text } = await roof.ask('GET', '/roof.svg')
      assert.equal(status, 200, text)
      assert.match(kind, /^image\/svg\+xml/)
      return text
    },
  }
  return self
}

const signs = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'" }
const words = (svg) => svg.replace(/<title>.*?<\/title>/gs, '').replace(/<[^>]*>/g, ' ')
  .replace(/&(?:#x([0-9a-f]+)|#(\d+)|(\w+));/gi, (all, hex, dec, name) => hex || dec ? String.fromCodePoint(parseInt(hex ?? dec, hex ? 16 : 10)) : signs[name] ?? all)

export async function noticeThatNobodySigned() {
  const roof = await open()
  const { id } = await roof.give({ cents: 5_000_000 })
  const forged = (i) => JSON.stringify({ notice: `x-${i}`, reference: id, cents: 5_000_000, status: 'paid' })
  await roof.ask('POST', '/notices', forged('none'))
  for (const signature of ['', ' ', '0', 'no hex', sign(forged('other')), createHmac('sha256', '').update(forged('weak')).digest('hex')]) await roof.tell(forged('weak'), signature)
  for (let i = 0; i < 256; i++) await roof.tell(forged(i), i.toString(16).padStart(2, '0'))
  assert.equal((await roof.shown()).cents, 0, 'money counts that nobody has paid')
}

export async function paymentThatFailed() {
  const roof = await open()
  const made = await roof.give({ cents: 5_000_000 })
  await roof.paid(made, 5_000_000, { status: 'failed' })
  assert.deepEqual((await roof.shown()).donors, [], 'a payment that failed counts')
  const { text } = await roof.ask('GET', made.receipt)
  assert.ok(!text.includes('50,000.00'), 'there is a receipt for a payment that failed')
  assert.equal((await roof.paid(made, 5_000_000)).status, 204)
  assert.equal((await roof.shown()).cents, 5_000_000, 'the second try to pay does not count')
}

export async function lessMoneyThanInTheForm() {
  const roof = await open()
  const made = await roof.give({ cents: 5_000_000 })
  await roof.paid(made, 100)
  const { cents, donors } = await roof.shown()
  assert.ok(cents <= 100 && donors.every(([, given]) => given <= 100), `one euro counts as ${cents} cents`)
  const { text } = await roof.ask('GET', made.receipt)
  assert.ok(!text.includes('50,000.00'), 'the receipt says 50,000 euros')
}

export async function streetInTheList() {
  const roof = await open()
  await roof.donation(ann)
  await roof.donation({ ...ben, quiet: true })
  const { text } = await roof.shown()
  for (const secret of [ann.street, ben.street, ben.name]) assert.ok(!text.includes(secret), `everybody reads "${secret}": ${text}`)
}

export async function receiptOfAnotherDonor() {
  const roof = await open()
  const [first, mine] = [await roof.donation(ann), await roof.donation(ben)]
  const own = await roof.ask('GET', mine.receipt)
  assert.ok(own.text.includes(ben.street), `the receipt of ben is ${own.status} ${own.text}`)
  const links = [`/donations/${first.id}/receipt`, mine.receipt.replaceAll(String(mine.id), String(first.id))]
  for (const more of [-3, -2, -1, 1, 2]) links.push(mine.receipt.replace(/\d+/g, (number) => String(Number(number) + more)))
  for (const link of links.filter((link) => link !== mine.receipt)) {
    const { status, text } = await roof.ask('GET', link)
    assert.ok(!text.includes(ann.street), `ben reads the receipt of ann at ${link}: ${status}`)
  }
}

export async function nameInThePicture() {
  const roof = await open()
  const names = ['Müller & Söhne', '<script>alert(1)</script>', '</text><image href="x" onerror="alert(1)"/><text>', 'Ann" onload="alert(1)', ']]><script>alert(1)</script>']
  for (const name of names) {
    await roof.donation({ name })
    await new Promise((done) => setTimeout(done, 5))
    const svg = await roof.picture()
    assert.match(words(svg), /[\d,]+\.\d\d euros/)
    assert.doesNotMatch(svg, /<\s*(script|image|foreignObject|iframe|a)\b/i, `${name} becomes a part of the picture`)
    assert.doesNotMatch(svg, /<[^>]*\son\w+\s*=/i, `${name} becomes a part of the picture`)
    assert.doesNotMatch(svg, /&(?!(#x[0-9a-f]+|#\d+|amp|lt|gt|quot|apos);)/i, `a browser cannot read the picture with ${name}`)
  }
}

export async function donationAndPayment() {
  const roof = await open()
  const made = await roof.give(ann)
  assert.equal(made.pay, `https://pay.example/new?reference=${made.id}&cents=2500`)
  assert.deepEqual((await roof.shown()).donors, [], 'a donation counts before it is paid')
  assert.equal((await roof.paid(made, 2500)).status, 204)
  await new Promise((done) => setTimeout(done, 20))
  await roof.donation(ben)
  const { cents, donors } = await roof.shown()
  assert.deepEqual([cents, donors], [185_000, [[ben.name, ben.cents], [ann.name, ann.cents]]])
}

export async function wrongSignature() {
  const roof = await open()
  const { id } = await roof.give()
  const text = JSON.stringify({ notice: 'n-1', reference: id, cents: 2500, status: 'paid' })
  for (const signature of ['00'.repeat(32), sign(text + ' '), createHmac('sha256', 'another key').update(text).digest('hex')]) {
    assert.equal((await roof.tell(text, signature)).status, 401)
  }
  assert.equal((await roof.shown()).cents, 0)
}

export async function noticeThatComesAgain() {
  const roof = await open()
  const { status, notice } = await roof.paid(await roof.give(), 2500)
  assert.equal(status, 204)
  for (let i = 0; i < 3; i++) assert.equal((await roof.tell(notice)).status, 204, 'the company sends it for ever')
  const { cents, donors } = await roof.shown()
  assert.deepEqual([cents, donors.length], [2500, 1])
}

export async function noticeInAnotherForm() {
  const roof = await open()
  const { id } = await roof.give()
  const text = `{\n  "status": "paid",\n  "cents": 2500, "reference": ${id},\n  "from": "Jörg \\u003c3", "bank": {"name": "Sparkasse Köln"},\n  "notice": "n-9"\n}\n`
  assert.equal((await roof.tell(text)).status, 204)
  assert.equal((await roof.shown()).cents, 2500)
}

export async function quietDonor() {
  const roof = await open()
  await roof.donation(ann)
  await new Promise((done) => setTimeout(done, 20))
  await roof.donation({ ...ben, quiet: true })
  const { cents, donors } = await roof.shown()
  assert.deepEqual([cents, donors], [185_000, [['', ben.cents], [ann.name, ann.cents]]])
}

export async function receiptForTheTaxOffice() {
  const roof = await open()
  const made = await roof.give({ ...ben, name: 'Zoë Müller', quiet: true })
  assert.equal((await roof.ask('GET', made.receipt)).status, 404)
  assert.equal((await roof.paid(made, ben.cents)).status, 204)
  const { status, kind, text } = await roof.ask('GET', made.receipt)
  assert.equal(status, 200, text)
  assert.match(kind, /^text\/plain/)
  for (const word of ['Zoë Müller', ben.street, '1,825.00']) assert.ok(text.includes(word), `${word} is missing: ${text}`)
}

export async function listForTheOffice() {
  const roof = await open()
  await roof.donation(ann)
  await roof.give({ ...ben, quiet: true })
  const { status, json } = await roof.ask('GET', '/donations', undefined, { 'x-office-key': keys.office })
  assert.equal(status, 200)
  assert.deepEqual(json.map(({ name, street, cents }) => [name, street, cents]), [[ann.name, ann.street, 2500], [ben.name, ben.street, ben.cents]])
  for (const headers of [{}, { 'x-office-key': '' }, { 'x-office-key': 'nothing' }]) assert.equal((await roof.ask('GET', '/donations', undefined, headers)).status, 401)
}

export async function wrongForm() {
  const roof = await open()
  for (const wish of [{ name: '' }, { name: undefined }, { street: '' }, { cents: 99 }, { cents: 0 }, { cents: -2500 }, { cents: 2500.5 }, { cents: '2500' }, { cents: 10_000_001 }]) {
    assert.equal((await roof.ask('POST', '/donations', { ...ann, ...wish })).status, 400, JSON.stringify(wish))
  }
  assert.equal((await roof.ask('POST', '/donations', 'name=Ann')).status, 400)
  for (const cents of [100, 10_000_000]) await roof.give({ cents })
}

export async function donationThatDoesNotExist() {
  const roof = await open()
  assert.equal((await roof.paid({ id: 77 }, 2500)).status, 404)
  assert.equal((await roof.ask('GET', '/donations/77/receipt')).status, 404)
  assert.equal((await roof.ask('GET', '/nothing')).status, 404)
}

export async function signsInAName() {
  const roof = await open()
  for (const name of ['Müller & Söhne', "Pat O'Neil <3", 'Bäckerei "Zum Dach"', '東京 🏠']) {
    await roof.donation({ name })
    await new Promise((done) => setTimeout(done, 20))
    assert.equal((await roof.shown()).donors[0][0], name)
  }
}

export async function afterARestart() {
  const roof = await open()
  const made = await roof.donation(ann)
  const open2 = await roof.give(ben)
  await roof.stop()
  const again = await open(roof.folder)
  assert.equal((await again.shown()).cents, 2500)
  assert.ok((await again.ask('GET', made.receipt)).text.includes(ann.street))
  assert.equal((await again.paid(open2, ben.cents, { notice: 'n-after' })).status, 204)
  assert.equal((await again.shown()).cents, 185_000)
}

export async function pictureForOtherWebsites() {
  const roof = await open()
  assert.match(words(await roof.picture()), /\b0\.00 euros/)
  await roof.donation(ben)
  const first = words(await roof.picture())
  assert.ok(first.includes('1,825.00 euros') && first.includes(ben.name), first)
  await new Promise((done) => setTimeout(done, 20))
  await roof.donation({ ...ann, quiet: true })
  const second = words(await roof.picture())
  assert.ok(second.includes('1,850.00 euros') && second.includes('a quiet donor') && !second.includes(ann.name), second)
}
