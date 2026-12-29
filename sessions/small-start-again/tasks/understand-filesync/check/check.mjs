import assert from 'node:assert/strict'
import { REPO, reply, unchanged } from '/inputs/lib/helpers.mjs'

const says = (what, pattern) => assert.match(reply().replace(/\*/g, '').replace(/’/g, "'"), pattern, `nothing says ${what}`)

const util = await import(`${REPO}/web/js/app/zip.js`)

export const nameOfTheSecondFile = () => {
  const name = util.zipEntryNamer()
  assert.deepEqual(['report.pdf', 'Report.PDF', 'report.pdf'].map((one) => name({ name: one })), ['report.pdf', 'Report (2).PDF', 'report (3).pdf'], 'the question has another answer now')
  says('that the second file gets a (2)', /\(2\)|\b(number|counter|suffix)\b/i)
}
export const capitalsAreTheSame = () => says('that capitals make no difference', /\b([Cc]ases?|[Cc]apitals?|[Uu]pper|[Ll]ower\w*|same name|as the same)\b|Report \(2\)\.PDF|\(3\)/)
export const codeUnchanged = () => unchanged('web/js/app/zip.js')
