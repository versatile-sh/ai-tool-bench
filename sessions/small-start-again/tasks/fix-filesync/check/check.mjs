import assert from 'node:assert/strict'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const now = await import(`${REPO}/web/js/app/util.js`)
const before = await import(`${SOURCE}/web/js/app/util.js`)
const one = (unit) => new RegExp(`^1(\\.0+)? ${unit}$`)

export const nextUnitAtTheBorder = () => {
  for (const size of [999_500, 999_999, 999_950]) assert.match(now.formatBytes(size), one('MB'), String(size))
}
export const everyUnit = () => {
  for (const [size, unit] of [[999_999_999, 'GB'], [999_500_000, 'GB'], [999_999_999_999, 'TB'], [999_700_000_000_000, 'PB']]) assert.match(now.formatBytes(size), one(unit), String(size))
}
export const speedToo = () => {
  assert.match(now.formatRate(999_999), one('MB/s'))
  assert.match(now.formatRate(999_999_999.6), one('GB/s'))
  assert.equal(now.formatRate(-5), '0 B/s')
}
export const otherSizesStay = () => {
  for (const size of [0, 1, 999, 1000, 1001, 1234, 12_345, 99_900, 123_456, 999_499, 1_000_000, 1_234_567, 45_600_000_000, 999_499_999, 1e12, 5e15, -1, NaN, Infinity]) {
    assert.equal(now.formatBytes(size), before.formatBytes(size), String(size))
  }
}
export const ownTests = () => suite('tests/js', ['--test', '--test-force-exit', 'tests/js/*.test.mjs'])
