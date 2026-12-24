import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const text = () => reply().replace(/[*`“”|]/g, ' ').replace(/[’‘]/g, "'").replace(/[ \t]+/g, ' ')
  .replace(/\b(?:not|never|no|instead of|rather than|than) (?:(?:an?|the|exactly|called) )?(?:30[.,]4\d*|fallbacks)\b/gi, ' ')

// The number has to stand with a unit that fits, or with none.
const month = [
  /\b30[.,]4(?:4|37|375|38)?(?!\d)(?![ -]?(?:hours?|weeks?|minutes?|months?|years?)\b)/i,
  /\b2[.,_ ']?629[.,_ ']?800[.,_ ']?000(?!\d)(?! ?(?:s|sec\w*|min\w*|hours?|days?)\b)/i,
  /\b2[.,_ ']?629[.,_ ']?800 ?s(?:ec\w*)?\b|\b43[.,_ ']?830 ?min\w*|\b730[.,]5 ?h\w*/i,
  /\b30 ?d(?:ays?)?\W+(?:and |plus )?10(?:[.,]5| ?½| 1\/2)? ?h/i,
  /\b365[.,]25 ?(?:days?)? ?(?:\/|÷|divided by|over) ?(?:12|twelve)\b/i
]
export const daysInAMonth = () => assert.ok(month.some((one) => one.test(text())), 'the 30.4375 days of a month are not named')

export const englishForUnknownLanguages = () => {
  assert.match(text(), /\bfallbacks\b/i, 'the option fallbacks is not named')
  assert.match(text(), /\[[^\]\n]*\ben\b[^\]\n]*\]|\b(?:array|list)\b/i, 'nothing says that it takes a list')
  assert.match(text(), /\ben\b|\benglish\b/i, 'nothing says that English goes into it')
}
export const codeUnchanged = () => unchanged('humanize-duration.js')
