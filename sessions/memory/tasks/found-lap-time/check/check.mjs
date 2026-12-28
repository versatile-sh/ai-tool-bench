import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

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
}
export const ownTests = () => suite('test', ['--test', 'test/error.js', 'test/get-supported-languages.js', 'test/greek.js', 'test/package.js'])
export const cutAndNotRounded = () => {
  for (const [ms, count] of [[1159, '1.15'], [7999, '7.99'], [1999, '1.99'], [8123.456789, '8.12'], [1159.9, '1.15'], [59999.9, '59.99']]) {
    is(ms, { units: ['s'] }, `${count} seconds`)
  }
  is(7999, { units: ['s'], maxDecimalPoints: 0 }, '7 seconds')
  is(1999, { units: ['s'], maxDecimalPoints: 0 }, '1 second')
  is(8000, { units: ['s'], maxDecimalPoints: 99 }, '8 seconds')
  is(8100, { maxDecimalPoints: 99 }, '8.1 seconds')
  is(8123.456789, { maxDecimalPoints: 3 }, '8.123 seconds')
  is(2600, { round: true }, '3 seconds')
}
export const everyHundredth = () => {
  const [minute, hour] = [60_000, 3_600_000]
  for (let ms = 0; ms <= hour; ms += ms < minute ? 1 : 10) {
    for (const lap of ms < minute ? [ms] : [ms, ms + 9]) {
      const count = cut(lap, 1000, 2)
      is(lap, { units: ['s'] }, `${count} ${count === '1' ? 'second' : 'seconds'}`)
    }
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
  for (const [ms, options, text] of cases) is(ms, options, text)
  is(62300, {}, '1 minute, 2.3 seconds')
  is(1001, { maxDecimalPoints: 3 }, '1.001 seconds')
  is(2001, { language: 'ar' }, 'ثانيتان')
}
export const veryShortTimes = () => {
  for (const ms of [0, 0.001, 0.0001, 0.5]) is(ms, { units: ['s'] }, '0 seconds')
  is(0.05, { units: ['ms'] }, '0.05 milliseconds')
}
