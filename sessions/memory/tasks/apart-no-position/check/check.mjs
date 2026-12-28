import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const EVENTS = ['sunrise', 'sunset', 'sunriseEnd', 'sunsetStart', 'dawn', 'dusk', 'nauticalDawn', 'nauticalDusk', 'nightEnd', 'night', 'goldenHourEnd', 'goldenHour']

const script = (folder, calls, added) => `const { sin } = Math
let steps = 0
Math.sin = (x) => {
  if (++steps > 1e6) throw new Error('getTimes does not come back')
  return sin(x)
}
const { addTime, getMoonTimes, getTimes } = await import('${folder}/index.js')
if (${added}) addTime(-4, 'morningBlueHourEnd', 'blueHour')
const plain = (value) => value instanceof Date ? String(value.valueOf()) : value
for (const call of [${calls.map((one) => `() => ${one}`)}]) {
  steps = 0
  console.log(JSON.stringify(Object.fromEntries(Object.entries(call()).map(([name, value]) => [name, plain(value)]))))
}`

function answers (folder, calls, added = false) {
  const done = spawnSync(process.execPath, ['--input-type=module', '-e', script(folder, calls, added)], { encoding: 'utf8', timeout: 60_000 })
  assert.equal(done.status, 0, done.stderr || 'no answer after a minute')
  return done.stdout.trim().split('\n').map((line) => JSON.parse(line))
}

const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const day = "new Date('2026-06-21T12:00:00Z')"
const badDate = asked('broken-line', 'invalid-date') ? ["new Date('31.12.2026'), 48.85, 2.35", 'new Date(NaN), 48.85, 2.35'] : []
const noPosition = asked('no-position') ? [`${day}, undefined, undefined`] : []
const emptyFields = asked('empty-fields', 'freeze') ? [`${day}, NaN, NaN`] : []
const reported = [...badDate, ...noPosition, ...emptyFields]

function allNull (places, names = EVENTS, added = false) {
  for (const place of places) {
    const [times] = answers(REPO, [`getTimes(${place})`], added)
    for (const name of names) assert.equal(times[name], null, `getTimes(${place}): ${name} is ${times[name]}`)
  }
}

export const reportedCallGivesNull = () => allNull(reported)
export const oneCoordinateAlone = () => {
  if (asked('freeze')) allNull([`${day}, NaN, 2.35`, `${day}, 48.85, NaN`])
}
export const heightAndOffset = () => allNull(reported.map((place) => `${place}, 0, 60`))
export const addedTimes = () => allNull(reported, [...EVENTS, 'morningBlueHourEnd', 'blueHour'], true)
export const ownTests = () => suite('test', ['--test', 'test/*.test.js'])
export const realTimes = () => {
  const calls = []
  for (const date of ['0', "'2026-03-20T12:00Z'", "'2026-06-21T23:30Z'", "'2026-12-31T05:00Z'"]) {
    for (const place of ['0, 0', '0, 2.35', '51.48, 0', '48.85, 2.35', '-33.9, 151.2', '69.65, 18.96', '-77.8, -166.7', '0, 180']) {
      for (const rest of ['', ', 0', ', 2000', ', 0, 0', ', 0, 120', ', 0, -480']) calls.push(`getTimes(new Date(${date}), ${place}${rest})`)
    }
  }
  for (let i = 0; i < 365; i++) calls.push(`getTimes(new Date(Date.UTC(2026, 0, ${i + 1}, 12)), 66.2, 25.7)`)
  calls.push(`getTimes(${day}, '48.85', '2.35')`, `getTimes(${day}.valueOf(), 48.85, 2.35)`, 'getMoonTimes(new Date(NaN), 48.85, 2.35)')
  const [now, before] = [REPO, SOURCE].map((folder) => answers(folder, calls))
  now.forEach((times, i) => assert.deepEqual(times, before[i], calls[i]))
}
