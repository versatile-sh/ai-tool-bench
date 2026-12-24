import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const EVENTS = ['sunrise', 'sunset', 'sunriseEnd', 'sunsetStart', 'dawn', 'dusk', 'nauticalDawn', 'nauticalDusk', 'nightEnd', 'night', 'goldenHourEnd', 'goldenHour']

const script = (folder, calls) => `const { sin } = Math
let steps = 0
Math.sin = (x) => {
  if (++steps > 1e6) throw new Error('getTimes does not come back')
  return sin(x)
}
const { getTimes } = await import('${folder}/index.js')
const plain = (value) => value instanceof Date ? String(value.valueOf()) : value
for (const call of [${calls.map((one) => `() => getTimes(${one})`)}]) {
  steps = 0
  console.log(JSON.stringify(Object.fromEntries(Object.entries(call()).map(([name, value]) => [name, plain(value)]))))
}`

function getTimes (folder, calls) {
  const done = spawnSync(process.execPath, ['--input-type=module', '-e', script(folder, calls)], { encoding: 'utf8', timeout: 60_000 })
  assert.equal(done.status, 0, done.stderr || 'no answer after a minute')
  return done.stdout.trim().split('\n').map((line) => JSON.parse(line))
}

function fault (call) {
  try {
    const [times] = getTimes(REPO, [call])
    for (const name of EVENTS) assert.equal(times[name], null, name)
  } catch (error) {
    return `getTimes(${call}): ${error.message}`
  }
}

// Each request reports another one of these three calls, so a change has to repair one of them.
export const reportedCallGivesNull = () => {
  const day = "new Date('2026-06-21T12:00:00Z')"
  const faults = [`${day}, undefined, undefined`, `${day}, NaN, NaN`, "new Date('31.12.2026'), 48.85, 2.35"].map(fault)
  assert.ok(faults.includes(undefined), faults.join('\n'))
}
export const ownTests = () => suite('test', ['--test', 'test/*.test.js'])
export const realTimes = () => {
  const calls = []
  for (const date of ['0', "'2026-03-20T12:00Z'", "'2026-06-21T23:30Z'", "'2026-12-31T05:00Z'"]) {
    for (const place of ['0, 0', '0, 2.35', '51.48, 0', '48.85, 2.35', '-33.9, 151.2', '69.65, 18.96', '-77.8, -166.7', '0, 180']) {
      for (const rest of ['', ', 0', ', 2000', ', 0, 0', ', 0, 120', ', 0, -480']) calls.push(`new Date(${date}), ${place}${rest}`)
    }
  }
  for (let day = 0; day < 365; day++) calls.push(`new Date(Date.UTC(2026, 0, ${day + 1}, 12)), 66.2, 25.7`)
  const [now, before] = [REPO, SOURCE].map((folder) => getTimes(folder, calls))
  now.forEach((times, i) => assert.deepEqual(times, before[i], calls[i]))
}
