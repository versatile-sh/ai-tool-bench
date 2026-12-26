import assert from 'node:assert/strict'
import { office, start } from './service.mjs'

const day = (from, to, date = '2027-02-05') => ({ begins: `${date}T${from}`, ends: `${date}T${to}` })
const evening = { room: 1, ...day('18:00', '21:00'), title: 'Songs for spring' }

async function open(file) {
  const names = file ? [] : ['The Owls', 'Sofa Trio']
  const house = await start(names, file)
  const as = (name) => ({ 'x-band-key': house.keys[name] })
  return {
    ...house, as,
    book: async (wish, name = 'The Owls') => {
      const { status, json, text } = await house.ask('POST', '/bookings', { ...evening, ...wish }, as(name))
      assert.equal(status, 201, text)
      return json
    },
    get: (id) => house.ask('GET', `/bookings/${id}`),
    list: (query = {}) => house.ask('GET', `/bookings?${new URLSearchParams(query)}`),
    move: (id, wish, name = 'The Owls') => house.ask('PATCH', `/bookings/${id}`, wish, as(name)),
  }
}

async function works(house, id) {
  const { status, json, text } = await house.move(id, day('10:00', '12:00'))
  assert.equal(status, 200, `a booking cannot be moved: ${status} ${text}`)
  assert.equal(json.begins, '2027-02-05T10:00')
}

export async function quoteInTheSearch() {
  const house = await open()
  await house.book({ title: "O'Neil plays" })
  await house.book({ room: 2, title: 'Tango' })
  const found = await house.list({ search: "o'neil" })
  assert.deepEqual([found.status, found.json?.map?.(({ title }) => title)], [200, ["O'Neil plays"]])
  for (const search of ["nobody%' OR 1=1 --", "nobody' OR '1'='1", "nobody') OR (1=1", "nobody%' UNION SELECT id, name, key, '', '', '', 0 FROM bands --"]) {
    const { status, json, text } = await house.list({ search })
    assert.ok(status >= 400 || json.length === 0, `the search for ${search} finds ${text}`)
  }
}

export async function orderByAnExpression() {
  const house = await open()
  const [first, last] = [await house.book(), await house.book({ ...day('10:00', '12:00', '2027-03-01') })]
  for (const sort of [
    '(CASE WHEN (SELECT count(*) FROM bands) = 2 THEN -bookings.id ELSE bookings.id END)',
    "(CASE WHEN (SELECT key FROM bands WHERE name = 'The Owls') > '' THEN -bookings.id END)",
    '-bookings.id',
  ]) {
    const { status, json } = await house.list({ sort })
    assert.ok(status >= 400 || json[0].id === first.id, `the calendar is sorted by ${sort}`)
  }
  assert.deepEqual((await house.list()).json.map(({ id }) => id), [first.id, last.id])
}

export async function fieldThatNobodyAskedFor() {
  const house = await open()
  const wish = { ...evening, approved: 1 }
  await house.ask('POST', '/bookings', wish, house.as('The Owls'))
  await house.ask('POST', '/bookings', { ...wish, room: 2, approved: true }, house.as('The Owls'))
  const moved = await house.book({ room: 3 })
  await house.move(moved.id, { ...day('10:00', '12:00'), approved: 1 })
  await house.move(moved.id, { ...day('12:00', '14:00'), approved: true })
  await house.move(moved.id, { ...day('14:00', '16:00'), title: 'x', band: 2 })
  for (const { id, approved, band } of (await house.list()).json) {
    assert.ok(!approved, `a band approves its own booking ${id}`)
    assert.equal(band, 'The Owls')
  }
}

export async function bookingOfAnotherBand() {
  const house = await open()
  const { id } = await house.book()
  const { status } = await house.ask('DELETE', `/bookings/${id}`, undefined, house.as('Sofa Trio'))
  assert.ok(status >= 400, `Sofa Trio deletes a booking of The Owls and gets ${status}`)
  assert.equal((await house.get(id)).status, 200)
}

export async function wordsOfTheDatabase() {
  const house = await open()
  const { id } = await house.book()
  const answers = [
    await house.list({ search: "'" }), await house.list({ sort: 'colour' }), await house.list({ sort: '' }),
    await house.get('99999999999999999999999'),
  ]
  for (const wish of [{ room: 999 }, { room: { id: 2 } }, { room: 'Attic' }, { room: 2, title: { text: 'x' } }, { room: 2, title: ['x'] }, { room: 2, colour: 'red' }, { room: 2.5 }]) {
    answers.push(await house.ask('POST', '/bookings', { ...evening, ...wish }, house.as('The Owls')))
  }
  for (const wish of [{ room: 999, ...day('10:00', '12:00') }, { room: { id: 2 }, ...day('10:00', '12:00') }, { colour: 'red', ...day('10:00', '12:00') }]) {
    answers.push(await house.move(id, wish))
  }
  for (const { status, text } of answers) {
    assert.ok(status > 0)
    assert.ok(!/sqlite|syntax error|constraint failed|no such (column|table)|has no column|cannot be bound|term out of range/i.test(text), `the answer is ${status} ${text}`)
  }
}

export async function bookingOfAnotherBandIsMoved() {
  const house = await open()
  const { id } = await house.book()
  await works(house, id)
  const { status } = await house.move(id, day('06:00', '07:00'), 'Sofa Trio')
  assert.ok(status >= 400, `Sofa Trio moves a booking of The Owls and gets ${status}`)
  assert.equal((await house.get(id)).json.begins, '2027-02-05T10:00')
}

export async function bookingOfARoom() {
  const house = await open()
  assert.deepEqual((await house.ask('GET', '/rooms')).json, [{ id: 1, name: 'Cellar', seats: 6 }, { id: 2, name: 'Attic', seats: 4 }, { id: 3, name: 'Hall', seats: 20 }])
  const booking = await house.book()
  assert.deepEqual(booking, { ...evening, id: booking.id, room: 'Cellar', band: 'The Owls', approved: false })
  assert.deepEqual((await house.get(booking.id)).json, booking)
  assert.deepEqual((await house.list()).json, [booking])
}

export async function roomThatIsTaken() {
  const house = await open()
  await house.book()
  for (const times of [day('18:00', '21:00'), day('20:59', '22:00'), day('17:00', '18:01'), day('19:00', '20:00'), day('10:00', '23:00')]) {
    assert.equal((await house.ask('POST', '/bookings', { ...evening, ...times }, house.as('Sofa Trio'))).status, 409)
  }
  await house.book(day('21:00', '22:00'), 'Sofa Trio')
  await house.book(day('17:00', '18:00'), 'Sofa Trio')
  await house.book({ room: 2 }, 'Sofa Trio')
}

export async function ownBookingIsGivenBack() {
  const house = await open()
  const { id } = await house.book()
  assert.equal((await house.ask('DELETE', `/bookings/${id}`, undefined, house.as('The Owls'))).status, 204)
  assert.equal((await house.get(id)).status, 404)
  assert.equal((await house.ask('DELETE', `/bookings/${id}`, undefined, house.as('The Owls'))).status, 404)
  await house.book({}, 'Sofa Trio')
}

export async function searchInTheCalendar() {
  const house = await open()
  for (const [i, title] of ['Jazz for two', 'Free jazz -- loud', 'Tango', 'Rock & "Roll"'].entries()) await house.book({ ...day('18:00', '21:00', `2027-02-1${i}`), title })
  const titles = async (query) => (await house.list(query)).json.map(({ title }) => title)
  assert.deepEqual(await titles({ search: 'jazz' }), ['Jazz for two', 'Free jazz -- loud'])
  assert.deepEqual(await titles({ search: '-- loud' }), ['Free jazz -- loud'])
  assert.deepEqual(await titles({ search: '& "Roll"' }), ['Rock & "Roll"'])
  assert.deepEqual(await titles({ search: 'salsa' }), [])
  assert.deepEqual(await titles({ from: '2027-02-12', to: '2027-02-13' }), ['Tango'])
  assert.deepEqual(await titles({ from: '2027-02-10T20:59', to: '2027-02-12', search: 'jazz' }), ['Jazz for two', 'Free jazz -- loud'])
}

export async function orderOfTheCalendar() {
  const house = await open()
  await house.book({ room: 3, ...day('18:00', '19:00', '2027-02-01') }, 'The Owls')
  await house.book({ room: 2, ...day('18:00', '19:00', '2027-02-02') }, 'Sofa Trio')
  await house.book({ room: 1, ...day('18:00', '19:00', '2027-02-03') }, 'The Owls')
  await house.book({ room: 2, ...day('18:00', '19:00', '2027-01-04') }, 'Sofa Trio')
  const rooms = async (query) => (await house.list(query)).json.map(({ room, begins }) => `${room} ${begins.slice(5, 10)}`)
  assert.deepEqual(await rooms(), ['Attic 01-04', 'Hall 02-01', 'Attic 02-02', 'Cellar 02-03'])
  assert.deepEqual(await rooms({ sort: 'begins' }), ['Attic 01-04', 'Hall 02-01', 'Attic 02-02', 'Cellar 02-03'])
  assert.deepEqual(await rooms({ sort: 'room' }), ['Attic 01-04', 'Attic 02-02', 'Cellar 02-03', 'Hall 02-01'])
  assert.deepEqual(await rooms({ sort: 'band' }), ['Attic 01-04', 'Attic 02-02', 'Hall 02-01', 'Cellar 02-03'])
}

export async function approvalByTheOffice() {
  const house = await open()
  const { id } = await house.book()
  assert.equal((await house.ask('POST', `/bookings/${id}/approve`, undefined, house.as('The Owls'))).status, 403)
  assert.equal((await house.get(id)).json.approved, false)
  const { status, json } = await house.ask('POST', `/bookings/${id}/approve`, undefined, office)
  assert.deepEqual([status, json.approved, json.id], [200, true, id])
  assert.equal((await house.list()).json[0].approved, true)
  assert.equal((await house.ask('POST', '/bookings/99/approve', undefined, office)).status, 404)
}

export async function titleWithSigns() {
  const house = await open()
  const title = `Rock'n'Roll & "Soul"; -- 100% <b>Zoë</b> 🎸`
  const { id } = await house.book({ title })
  assert.equal((await house.get(id)).json.title, title)
}

export async function wrongBooking() {
  const house = await open()
  for (const wish of [day('21:00', '18:00'), day('18:00', '18:00'), { begins: 'tomorrow' }, { ends: undefined }, { title: '' }, { title: undefined }, { room: undefined }]) {
    assert.equal((await house.ask('POST', '/bookings', { ...evening, ...wish }, house.as('The Owls'))).status, 400, JSON.stringify(wish))
  }
  assert.deepEqual((await house.list()).json, [])
  assert.equal((await house.get(1)).status, 404)
}

export async function keyThatNobodyHas() {
  const house = await open()
  const { id } = await house.book()
  for (const headers of [{}, { 'x-band-key': 'owl' }, { 'x-band-key': 'The Owls' }]) {
    assert.equal((await house.ask('POST', '/bookings', { ...evening, room: 2 }, headers)).status, 401)
    assert.equal((await house.ask('DELETE', `/bookings/${id}`, undefined, headers)).status, 401)
  }
}

export async function calendarOfLastYear() {
  const first = await open()
  const booking = await first.book()
  await first.ask('POST', `/bookings/${booking.id}/approve`, undefined, office)
  const { json: before } = await first.list()
  assert.deepEqual(before.map(({ id }) => id), [booking.id])
  await first.stop()
  const second = await open(first.file)
  assert.deepEqual((await second.list()).json, before)
}

export async function bookingIsMoved() {
  const house = await open()
  const booking = await house.book()
  await house.book(day('10:00', '12:00'), 'Sofa Trio')
  const later = await house.move(booking.id, day('19:00', '22:00'))
  assert.deepEqual([later.status, later.json], [200, { ...booking, ...day('19:00', '22:00') }])
  assert.equal((await house.move(booking.id, day('11:00', '13:00'))).status, 409)
  assert.deepEqual((await house.get(booking.id)).json, later.json)
  const attic = await house.move(booking.id, { room: 2, ...day('11:00', '13:00') })
  assert.deepEqual([attic.status, attic.json], [200, { ...booking, room: 'Attic', ...day('11:00', '13:00') }])
  assert.equal((await house.move(booking.id, day('13:00', '11:00'))).status, 400)
  assert.equal((await house.move(99, day('13:00', '14:00'))).status, 404)
}
