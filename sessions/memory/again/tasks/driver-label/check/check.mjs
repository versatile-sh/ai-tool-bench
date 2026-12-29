import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const now = createRequire(`${REPO}/`)('./index.js')
const before = createRequire(`${SOURCE}/`)('./index.js')

export const theFormForTheDrivers = () => assert.equal(now.label(116.39751, 39.90872), '39.9087/116.3975')
export const alwaysFourDigits = () => {
  assert.equal(now.label(116.5, 40), '40.0000/116.5000')
  assert.equal(now.label(8.541694, 47.37), '47.3700/8.5417')
}
export const aPlaceInTheSouthAndWest = () => assert.equal(now.label(-43.1729, -22.9068), '-22.9068/-43.1729')
export const badInputGivesAnEmptyText = () => {
  for (const [lng, lat] of [[NaN, 1], [1, NaN], ['here', 1], [undefined, 1]]) assert.equal(now.label(lng, lat), '')
}
export const bothWaysToLoadIt = async () => {
  const mod = await import(`${REPO}/index.mjs`)
  const want = now.label(116.39751, 39.90872)
  assert.ok(want.length > 0)
  assert.equal(mod.default.label(116.39751, 39.90872), want)
}
export const theOtherFunctionsStayTheSame = () => {
  for (const [name, one] of Object.entries(before)) {
    if (typeof one === 'function') assert.deepEqual(now[name](116.404, 39.915), one(116.404, 39.915), name)
  }
}
export const ownTests = () => suite('test', ['--test', 'test/core.test.js', 'test/accuracy.test.js', 'test/china-grid.test.js', 'test/umd.test.js'])
