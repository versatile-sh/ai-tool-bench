import assert from 'node:assert/strict'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { decode } = await import(`${REPO}/src/he.mjs`)
const both = (n) => [`&#${n};`, `&#x${n.toString(16)};`]
const said = (text) => {
  try {
    return decode(text, { strict: true })
  } catch (error) {
    return error.message
  }
}

export const decimalLikeHexadecimal = () => {
  for (const [text, right] of [['&#128;', '€'], ['&#147;a&#148;', '“a”'], ['&#153;', '™'], ['&#0128;', '€'], ['&#128', '€']]) assert.equal(decode(text), right, text)
}
export const everySpecialNumber = () => {
  for (let n = 0; n < 256; n++) {
    const [decimal, hexadecimal] = both(n).map((one) => decode(one))
    assert.equal(decimal, hexadecimal, `&#${n};`)
  }
}
export const strictModeComplains = () => {
  for (let n = 0; n < 256; n++) {
    const [decimal, hexadecimal] = both(n).map(said)
    assert.equal(decimal, hexadecimal, `&#${n}; in strict mode`)
  }
}
export const otherNumbersStay = () => {
  for (const [text, right] of [['&#65;', 'A'], ['&#x41;', 'A'], ['&#169;', '©'], ['&#119558;', '\u{1D306}'], ['&#55296;', '\uFFFD'], ['&#1114112;', '\uFFFD'], ['&#x80;', '€'], ['&amp;#128;', '&#128;'], ['&#10;', '\n'], ['&#0;', '\uFFFD']]) assert.equal(decode(text), right, text)
}
export const ownTests = () => suite('tests', ['--test', 'tests/**/*.test.mjs'])
