import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const now = createRequire(import.meta.url)(`${REPO}/index.js`)
const before = createRequire(import.meta.url)(`${SOURCE}/index.js`)
const ALL = ['bd09togcj02', 'gcj02tobd09', 'wgs84togcj02', 'gcj02towgs84', 'gcj02towgs84Exact', 'wgs84tobd09', 'bd09towgs84', 'bd09towgs84Iterative']

const invalid = (names, pairs) => {
  for (const name of names) {
    for (const [lng, lat] of pairs) assert.deepEqual(now[name](lng, lat), [NaN, NaN], `${name}(${JSON.stringify(lng)}, ${JSON.stringify(lat)})`)
  }
}

export const emptyCellIsNoZero = () => invalid(['wgs84togcj02', 'gcj02tobd09', 'wgs84tobd09'], [['', ''], ['116.4', ''], ['', '39.9'], [116.4, '']])
export const spacesAreEmptyToo = () => invalid(['wgs84togcj02', 'gcj02tobd09', 'wgs84tobd09'], [[' ', ' '], ['116.4', '  '], ['\t', 39.9]])
export const everyConversion = () => invalid(ALL, [['', ''], [116.4, ''], ['', 39.9], [null, null], ['abc', 1]])
export const zeroStaysANumber = () => {
  for (const name of ALL) {
    for (const pair of [[0, 0], ['0', '0'], [9.4, 0], ['9.4', '0'], [0, 51.5], ['116.404', '39.915'], [' 116.404 ', 39.915]]) {
      const got = now[name](...pair)
      assert.ok(got.every(Number.isFinite), `${name}(${pair}) gives ${got}`)
      assert.deepEqual(got, before[name](...pair), `${name}(${pair})`)
    }
  }
}
export const ownTests = () => suite('test', ['--test', 'test/core.test.js', 'test/accuracy.test.js', 'test/china-grid.test.js', 'test/umd.test.js'])
