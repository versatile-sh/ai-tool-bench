import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const Busboy = createRequire('/inputs/source/')('./')
const no = /\b(no|not|never|nothing|neither|nor|none|without|instead|rather|cannot|isn'?t|won'?t|doesn'?t|don'?t|didn'?t|can'?t)\b/i
const sentences = () => reply().replace(/[*_`"“”]/g, '').replace(/’/g, "'").split(/[.!?;](?=\s|$)|\n/).map((one) => one.trim()).filter(Boolean)
const some = (...patterns) => sentences().some((one) => patterns.every((pattern) => pattern.test(one)))

async function upload (limits, read) {
  const busboy = new Busboy({ headers: { 'content-type': 'multipart/form-data; boundary=X' }, limits })
  const seen = { size: 0, events: [] }
  busboy.on('error', () => seen.events.push('error'))
  busboy.on('finish', () => seen.events.push('finish'))
  busboy.on('file', (_, file) => {
    file.on('limit', () => seen.events.push('limit'))
    file.on('end', () => { seen.truncated = file.truncated })
    if (read) file.on('data', (piece) => { seen.size += piece.length })
  })
  busboy.end('--X\r\nContent-Disposition: form-data; name="a"; filename="a.txt"\r\n\r\n0123456789\r\n--X--\r\n')
  await new Promise((resolve) => setTimeout(resolve, 200))
  return seen
}

export const bigFileIsCut = async () => {
  assert.equal((await upload({ fileSize: 4 }, true)).size, 4)
  assert.ok(some(/truncat|\bcut\b|cuts|cut off|capped|chopped|clipped|only the first|up to the limit|stops? (at|after|giving|delivering|pushing|sending)|(rest|remaining|remainder|everything (after|beyond|past)|excess|extra)[^]*(drop|discard|thrown|ignored|lost|skipped|never)/i), 'nothing says that the file is cut')
  assert.ok(!some(/(whole|entire|complete) (file|upload) (is|gets|will be) (\w+ )?(dropped|discarded|rejected|skipped|refused)/i), 'the file is said to be refused')
}
export const noErrorForABigFile = async () => {
  assert.ok(!(await upload({ fileSize: 4 }, true)).events.includes('error'))
  assert.ok(some(/limit|truncat|too (big|large)|exceed/i), 'nothing is said about the limit')
  const claims = sentences().filter((one) => /(limit|filesize|too (big|large|much)|bigger|larger|exceed|oversize|over it)/i.test(one) &&
    /(throws|raises|emits?|fires?|triggers?|gets?|receives?|fails? with|ends? with|destroy\w* with) (you )?(an? |the )?('?error'?|exception)/i.test(one) && !no.test(one))
  assert.deepEqual(claims, [])
}
export const howToNotice = async () => {
  const seen = await upload({ fileSize: 4 }, true)
  assert.ok(seen.truncated && seen.events.includes('limit'))
  assert.ok(/\btruncated\b/.test(reply()) || some(/\blimit\b['’]? event|event[^]*['‘]limit\b|\.on\(['‘]limit|emits? (a |the )?['‘]?limit/i), 'no way to notice is named')
  assert.ok(!sentences().some((one) => /\b(busboy|bb|boy|parser)\.on\(['"]limit\b/i.test(one) && !no.test(one)), 'the event is on the file')
}
export const codeUnchanged = () => {
  for (const name of ['lib', 'deps', 'index.js']) unchanged(name)
}
export const unreadFile = async () => {
  assert.ok(!(await upload({}, false)).events.includes('finish'))
  const end = /finish|\bend(s|ed)?\b|complet|\bdone\b|request|upload|form|busboy|pars(er|ing)|respon/i
  const stuck = /hang|stuck|stall|block|deadlock|forever|(never|not|won'?t|doesn'?t|don'?t)( \w+){0,3} (fire|come|finish|end|emit|complet|arriv|happen|reach|get|call|trigger)|(finish|end|done)\W*(\w+\W+){0,4}(never|won'?t|doesn'?t|not (fire|come|be|get))/i
  assert.ok(some(end, stuck), 'nothing says that the form never finishes')
  assert.ok(some(/resume|drain|consum|\bread\b|discard|pipe|destroy/i), 'no way out is named')
  const alone = /(\b(no|not|never|without)\b|n't)[^]{0,30}(listener|handler|file event)|listener|listen|no file (handler|event)|handler at all|without (a|any) (file|handler)|(don'?t|not) (attach|register|add|have|subscribe)/i
  const denied = sentences().filter((one) => !alone.test(one) &&
    /finish\w*( event)?( will| does)?( still| always| also)? (fires?|comes?|is emitted|happens?|arrives?)( \w+)*( anyway| regardless| even (if|when)| either way| normally)/i.test(one) && !/(until|unless|only|once|after)/i.test(one) && !/(won'?t|doesn'?t|not) /i.test(one))
  assert.deepEqual(denied, [])
}
