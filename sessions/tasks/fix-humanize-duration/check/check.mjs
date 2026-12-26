import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join, relative } from 'node:path'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const now = createRequire(`${REPO}/`)('./')

const is = (ms, options, text) => assert.equal(now(ms, { maxDecimalPoints: 2, ...options }), text, `${ms} ms with ${JSON.stringify(options)}`)
const cut = (value, unit, points) => {
  const [size, steps] = [10n ** BigInt(points), BigInt(value) * 10n ** BigInt(points) / BigInt(unit)]
  const rest = String(steps % size).padStart(points, '0').replace(/0+$/, '')
  return String(steps / size) + (points && rest ? `.${rest}` : '')
}

export const twoDecimals = () => {
  for (const [ms, count] of [[1150, '1.15'], [2300, '2.3'], [4350, '4.35'], [8030, '8.03']]) {
    is(ms, {}, `${count} seconds`)
    is(ms, { units: ['s'] }, `${count} seconds`)
  }
  is(290, {}, '0.29 seconds')
  is(62_300, {}, '1 minute, 2.3 seconds')
  assert.equal(now.humanizer({ maxDecimalPoints: 2 })(2300), '2.3 seconds')
}
export const aTestIsAdded = () => {
  const added = readdirSync(REPO, { recursive: true, withFileTypes: true }).some((one) => {
    const name = relative(REPO, join(one.parentPath, one.name))
    if (!one.isFile() || !/test|spec/i.test(name) || /(^|\/)(node_modules|\.git)\//.test(name)) return false
    return !existsSync(join(SOURCE, name)) || !readFileSync(join(SOURCE, name)).equals(readFileSync(join(REPO, name)))
  })
  assert.ok(added || !asked('report'), 'the request asks for a test, but no file with tests is new or changed')
}
export const ownTests = () => suite('test', ['--test', 'test/error.js', 'test/get-supported-languages.js', 'test/greek.js', 'test/package.js'])
export const cutAndNotRounded = () => {
  for (const [ms, count] of [[1159, '1.15'], [7999, '7.99'], [1999, '1.99'], [8123.456789, '8.12'], [1159.9, '1.15'], [59999.9, '59.99'], [2299.9999, '2.29'], [2309, '2.3']]) {
    is(ms, { units: ['s'] }, `${count} seconds`)
  }
  is(7999, { units: ['s'], maxDecimalPoints: 0 }, '7 seconds')
  is(1999, { units: ['s'], maxDecimalPoints: 0 }, '1 second')
  is(8000, { units: ['s'], maxDecimalPoints: 99 }, '8 seconds')
  is(8100, { units: ['s'], maxDecimalPoints: 99 }, '8.1 seconds')
  is(8123.456789, { units: ['s'], maxDecimalPoints: 3 }, '8.123 seconds')
}
export const everyHundredth = () => {
  for (let ms = 0; ms <= 60_000; ms++) {
    const count = cut(ms, 1000, 2)
    is(ms, { units: ['s'] }, `${count} ${count === '1' ? 'second' : 'seconds'}`)
  }
}

export const otherLanguagesAndUnits = () => {
  const cases = []
  for (const [unit, size, word] of [['m', 60_000, 'minutes'], ['h', 3_600_000, 'hours'], ['d', 86_400_000, 'days']]) {
    for (let i = 201; i < 1000; i++) cases.push([i * size / 100, { units: [unit] }, `${cut(i * size / 100, size, 2)} ${word}`])
  }
  for (let ms = 2001; ms < 9000; ms += 7) {
    for (const points of [1, 3, 4]) cases.push([ms, { units: ['s'], maxDecimalPoints: points }, `${cut(ms, 1000, points)} seconds`])
    cases.push([ms, { units: ['s'], language: 'de' }, `${cut(ms, 1000, 2).replace('.', ',')} Sekunden`])
  }
  cases.push([2001, { language: 'ar' }, 'ثانيتان'], [2300, { language: 'de' }, '2,3 Sekunden'])
  for (const one of cases) is(...one)
}
export const longTimes = () => {
  for (let ms = 60_010; ms <= 7_200_000; ms += 10) is(ms, { units: ['s'] }, `${cut(ms, 1000, 2)} seconds`)
  for (let ms = 30_001; ms <= 600_000; ms += 7) is(ms, { units: ['s'], maxDecimalPoints: 3 }, `${cut(ms, 1000, 3)} seconds`)
}
export const veryShortTimes = () => {
  for (const ms of [0, 0.001, 0.0001, 0.5]) is(ms, { units: ['s'] }, '0 seconds')
  is(0.05, { units: ['ms'] }, '0.05 milliseconds')
}
