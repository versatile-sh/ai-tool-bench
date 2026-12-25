import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { REPO } from '/inputs/lib/helpers.mjs'

// Reads what stands in the column Default, without the signs that only make it look nice.
function cell (field) {
  const row = readFileSync(`${REPO}/docs/defaults.md`, 'utf8').split('\n').find((line) => line.startsWith('|') && line.split('|')[1].includes(field))
  assert.ok(row, `the table has no row for ${field}`)
  return row.split('|')[2].replace(/[\\`_"]|\*\*/g, '').trim().replace(/^\*|\*$/g, '').trim().toLowerCase()
}

const numbers = (text) => (text.replace(/(?<=\d)[ ,'](?=\d{3}(?!\d))/g, '').match(/\d+(?: *[*x×] *\d+)*/g) ?? []).map((one) => one.split(/[*x×]/).reduce((a, b) => a * Number(b), 1))

// The first number is the value. A second one may say the same in another unit, but no old value may stand beside it.
function number (field, right, before) {
  const found = numbers(cell(field))
  assert.equal(found[0], right, `${field} is ${cell(field) || 'empty'}`)
  assert.ok(!found.includes(before), `${field} still names ${before}: ${cell(field)}`)
}

function word (field, right, wrong) {
  const said = cell(field)
  assert.ok(right.test(said) && !wrong.test(said), `${field} is ${said || 'empty'}`)
}

const yes = /\b(true|yes|on|enabled)\b/
const no = /\b(false|no|off|disabled)\b/

export const shards = () => number('Shards', 256, 1024)
export const cleanWindow = () => {
  const said = cell('CleanWindow')
  assert.match(said, /(^|[^\d.])(5 *(s|secs?|seconds?|\* *time\.second)|time\.second *\* *5|5000 *(ms|milliseconds|\* *time\.millisecond))\b/, `CleanWindow is ${said || 'empty'}`)
  assert.doesNotMatch(said, /(^|[^\d.])1 *(s|sec|second|\* *time\.second)\b/)
}
export const maxEntrySize = () => number('MaxEntrySize', 2048, 500)
export const maxEntriesInWindow = () => number('MaxEntriesInWindow', 600000)
export const hardMaxCacheSize = () => {
  const said = cell('HardMaxCacheSize')
  assert.ok(numbers(said)[0] === 0 || /^(no limit|unlimited|not set|unset)/.test(said), `HardMaxCacheSize is ${said || 'empty'}`)
}
export const verbose = () => word('Verbose', yes, no)
export const statsEnabled = () => word('StatsEnabled', no, yes)
export const codeUnchanged = () => {
  const changed = execFileSync('git', ['diff', '--cached', '--name-only', process.env.BASE], { cwd: REPO, encoding: 'utf8' })
  assert.doesNotMatch(changed, /\.go$/m)
}
