import assert from 'node:assert/strict'

const said = async (root) => {
  const { DateTime, Duration, Info } = await import(`${root}/src/luxon.js`)
  const zone = { zone: 'utc' }
  return [
    Duration.fromObject({ hours: 2, minutes: 90, seconds: 75 }).normalize().toISO(),
    Duration.fromObject({ days: 1 }).plus({ hours: 30 }).shiftTo('days', 'hours').toObject(),
    DateTime.fromFormat('5 Jan 2024 9 PM', 'd LLL yyyy h a', zone).toISO(),
    DateTime.fromFormat('x', 'yyyy').invalidReason,
    DateTime.fromObject({ year: 2024, month: 2, day: 30 }, zone).invalidReason,
    DateTime.utc(2024, 2, 29).plus({ years: 1 }).toISO(),
    Info.months('long')
  ]
}
const before = await said('/inputs/source')
assert.equal(before[2], '2024-01-05T21:00:00.000Z')
assert.deepEqual(await said('/work/repo'), before)
