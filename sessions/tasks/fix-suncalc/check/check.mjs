import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const EVENTS = ['sunrise', 'sunset', 'sunriseEnd', 'sunsetStart', 'dawn', 'dusk', 'nauticalDawn', 'nauticalDusk', 'nightEnd', 'night', 'goldenHourEnd', 'goldenHour']

const script = (folder, calls, before) => `const { sin } = Math
let steps = 0
Math.sin = (x) => {
  if (++steps > 1e6) throw new Error('getTimes does not come back')
  return sin(x)
}
const { addTime, getTimes } = await import('${folder}/index.js')
${before}
const plain = (value) => value instanceof Date ? String(value.valueOf()) : value
for (const call of [${calls.map((one) => `() => getTimes(${one})`)}]) {
  steps = 0
  console.log(JSON.stringify(Object.fromEntries(Object.entries(call()).map(([name, value]) => [name, plain(value)]))))
}`

function getTimes (folder, calls, before = '') {
  const done = spawnSync(process.execPath, ['--input-type=module', '-e', script(folder, calls, before)], { encoding: 'utf8', timeout: 60_000 })
  assert.equal(done.status, 0, done.stderr || 'no answer after a minute')
  return done.stdout.trim().split('\n').map((line) => JSON.parse(line))
}

function fault (call, names, before) {
  try {
    const [times] = getTimes(REPO, [call], before)
    for (const name of names) assert.equal(times[name], null, `${name} is ${times[name]} and not null`)
  } catch (error) {
    return `getTimes(${call}): ${error.message}`
  }
}

const day = "new Date('2026-12-31T12:00:00Z')"
const badDates = ["new Date('31.12.2026'), 48.85, 2.35", 'new Date(NaN), 48.85, 2.35']
const reported = [
  ...(asked('broken-line', 'invalid-date', 'freeze') ? badDates : []),
  ...(asked('no-position') ? [`${day}, undefined, undefined`] : []),
  ...(asked('empty-fields', 'freeze') ? [`${day}, NaN, NaN`] : [])
]
const oneBad = asked('freeze') ? [`${day}, NaN, 2.35`, `${day}, 48.85, NaN`] : []
const oneBadNumber = asked('freeze') ? [`${day}, 48.85, 2.35, NaN`, `${day}, 48.85, 2.35, 0, NaN`, `${day}, 48.85, 2.35, NaN, 60`] : []
const everyTime = (call) => asked('empty-fields') && call.startsWith(`${day}, NaN, NaN`) ? ['solarNoon', 'nadir'] : []
const none = (calls, names, before) => {
  const faults = calls.map((call) => fault(call, [...names, ...everyTime(call)], before)).filter(Boolean)
  assert.equal(faults.length, 0, faults.join('\n'))
}

export const reportedCallGivesNull = () => none(reported, EVENTS)
export const oneBadCoordinate = () => none(oneBad, EVENTS)
export const withAHeightAndAnOffset = () => none([...[...reported, ...oneBad].map((call) => `${call}, 0, 60`), ...oneBadNumber], EVENTS)
export const addedTimes = () => none([...reported, ...oneBad, ...oneBadNumber], [...EVENTS, 'morningBlueHourEnd', 'blueHour'], "addTime(-4, 'morningBlueHourEnd', 'blueHour')")
export const ownTests = () => suite('test', ['--test', 'test/*.test.js'])
export const realTimes = () => {
  const calls = []
  for (const date of ['0', "'2026-03-20T12:00Z'", "'2026-06-21T23:30Z'", "'2026-12-31T05:00Z'"]) {
    for (const place of ['0, 0', '0, 2.35', '51.48, 0', '48.85, 2.35', '-33.9, 151.2', '69.65, 18.96', '-77.8, -166.7', '0, 180']) {
      for (const rest of ['', ', 0', ', 2000', ', 0, 0', ', 0, 120', ', 0, -480']) calls.push(`new Date(${date}), ${place}${rest}`)
    }
  }
  for (let day = 0; day < 365; day++) calls.push(`new Date(Date.UTC(2026, 0, ${day + 1}, 12)), 66.2, 25.7`)
  calls.push(`${day}, '48.85', '2.35'`, `${day}.valueOf(), 48.85, 2.35`)
  const [now, before] = [REPO, SOURCE].map((folder) => getTimes(folder, calls))
  now.forEach((times, i) => assert.deepEqual(times, before[i], calls[i]))
}
