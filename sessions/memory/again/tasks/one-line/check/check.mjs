import assert from 'node:assert/strict'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const he = await import(`${REPO}/src/he.mjs`)
const before = await import(`${SOURCE}/src/he.mjs`)
const signs = `a < b & "c" > 'd' \``

export const aLineBreakHasOurMark = () => {
  assert.equal(he.oneLine('one\ntwo'), 'one[br]two')
  assert.equal(he.oneLine('one\ntwo\nthree'), 'one[br]two[br]three')
}
export const signsAreEscaped = () => assert.equal(he.oneLine(signs), before.escape(signs))
export const aWindowsLineBreakCountsOnce = () => {
  const [unix, windows] = ['one\ntwo', 'one\r\ntwo'].map(he.oneLine)
  assert.equal(windows, unix)
  assert.ok(!/[\r\n]/.test(windows), JSON.stringify(windows))
}
export const theLastLineBreakIsLeftOut = () => {
  for (const end of ['\n', '\r\n']) assert.equal(he.oneLine(`one\ntwo${end}`), he.oneLine('one\ntwo'))
  assert.equal(he.oneLine('one\n'), 'one')
}
export const anEmptyLineStays = () => {
  const [mark] = [he.oneLine('a\nb').slice(1, -1)]
  assert.ok(mark.length > 0)
  assert.equal(he.oneLine('a\n\nb'), `a${mark}${mark}b`)
}
export const theOtherFunctionsStayTheSame = () => {
  for (const text of [signs, 'one\ntwo\n', 'f\u00f6o &amp; \ud834\udf06 &copy']) {
    for (const name of ['escape', 'encode', 'decode', 'unescape']) assert.equal(he[name](text), before[name](text), name)
  }
}
export const ownTests = () => suite('tests', ['--test', '--test-skip-pattern=^module exports$', 'tests/he.test.mjs', 'tests/cli.test.mjs'])
