import assert from 'node:assert/strict'
import { run, suite } from '/inputs/lib/helpers.mjs'

const colored = '\x1b[1ma \x1b[31mb\x1b[39m c\x1b[22m'
const program = 'process.stdout.write(JSON.stringify(require("./picocolors.js").strip(JSON.parse(process.argv[1]))))'

function strip (text, env) {
  const done = run(['-e', program, JSON.stringify(text)], env)
  assert.equal(done.status, 0, done.err)
  return JSON.parse(done.out)
}

export const takesColorsOut = () => assert.equal(strip(colored, { FORCE_COLOR: '1' }), 'a b c')
export const worksWhenColorsAreOff = () => assert.equal(strip(colored, { NO_COLOR: '1' }), 'a b c')
export const ownTests = () => suite('tests', ['tests/test.js'], { FORCE_COLOR: '1' })
export const otherTextStaysTheSame = () => {
  for (const text of ['', 'a [31m b', 'list[0]', '100%']) assert.equal(strip(text, { FORCE_COLOR: '1' }), text)
}
