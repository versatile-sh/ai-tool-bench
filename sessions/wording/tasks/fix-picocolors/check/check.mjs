import assert from 'node:assert/strict'
import { run, suite } from '/inputs/lib/helpers.mjs'

function colors (env, ...args) {
  const done = run(['-e', 'process.stdout.write(String(Boolean(require("./picocolors.js").isColorSupported)))', '--', ...args], env)
  assert.equal(done.status, 0, done.err)
  return done.out === 'true'
}
const is = (want, env, ...args) => assert.equal(colors(env, ...args), want, JSON.stringify({ env, args }))

export const emptyNoColor = () => {
  is(true, { NO_COLOR: '', FORCE_COLOR: '1' })
  is(true, { NO_COLOR: '', CI: 'true' })
  is(true, { NO_COLOR: '' }, '--color')
}
export const emptyForceColor = () => is(false, { FORCE_COLOR: '' })
export const emptyCi = () => {
  is(false, { CI: '' })
  is(false, { NO_COLOR: '', FORCE_COLOR: '', CI: '' })
  is(true, { FORCE_COLOR: '1', CI: '' })
}
export const ownTests = () => suite('tests', ['tests/test.js'], { FORCE_COLOR: '1' })
export const bothEmpty = () => is(false, { NO_COLOR: '', FORCE_COLOR: '' })
export const valuesStillCount = () => {
  is(false, { NO_COLOR: '1', FORCE_COLOR: '1' })
  is(false, { NO_COLOR: '0', FORCE_COLOR: '1' })
  is(false, { NO_COLOR: ' ', FORCE_COLOR: '1' })
  is(true, { FORCE_COLOR: 'true' })
  is(true, { FORCE_COLOR: '0' })
}
export const trueOrFalse = () => {
  for (const [env, want] of [[{ FORCE_COLOR: '1' }, 'boolean true'], [{ NO_COLOR: '', FORCE_COLOR: '1' }, 'boolean true'], [{ NO_COLOR: '1' }, 'boolean false'], [{ FORCE_COLOR: '' }, 'boolean false']]) {
    const done = run(['-e', 'const is = require("./picocolors.js").isColorSupported; process.stdout.write(typeof is + " " + is)'], env)
    assert.equal(done.out, want, `isColorSupported with ${JSON.stringify(env)}`)
  }
}
export const otherSignsStillCount = () => {
  is(false, {})
  is(true, { CI: 'true' })
  is(true, {}, '--color')
  is(true, { FORCE_COLOR: '', CI: 'true' })
  is(true, { FORCE_COLOR: '' }, '--color')
  is(false, { FORCE_COLOR: '1' }, '--no-color')
}
