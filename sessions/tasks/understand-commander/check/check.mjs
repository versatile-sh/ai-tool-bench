import assert from 'node:assert/strict'
import { SOURCE, reply, unchanged } from '/inputs/lib/helpers.mjs'

const no = "(?:\\b(?:would|could|should|do|does|did|is|are|was|were|has|have|must|need|wo|ca)n'?t\\b|\\b(?:not|never|no|cannot|cant|dont|doesnt|didnt|wont|isnt|nor|neither|without|only|nothing)\\b|n't\\b)"
const E = '(?:\\benv\\w*(?:\\W+var\\w*)?|\\bvariable\\b|\\b5000\\b)'
const I = '(?:\\bimpl[iy]\\w*(?:\\W+(?:values?|ones?|port|9000))*|--dev\\b|\\bdev\\W+flag|\\b(?:the|your|a) flag\\b|\\b9000\\b)'
const beats = '(?:w[io]ns?\\b|winn\\w+|beat\\w*|over+[rw]\\w*|overid\\w*|replac\\w*|trump\\w*|outrank\\w*|tak\\w+ (?:precedence|priority|over)|(?:has|have|get|gets|got|with) (?:\\w+ )?(?:precedence|priority)|preced\\w+|stronger|higher|more important|stays?\\b|stands\\b|kept\\b|survives?\\b)'
const loses = '(?:los\\w+\\b|weak\\w*|lower|fall-?\\s?back|ignored|skipped|beaten|last resort|dropped|discarded|overridden|overwritten|overruled|replaced)'
const active = '(?:overrid(?:e|es|ing)|overrul(?:e|es)|overwrit(?:e|es)|replaces?|beats?|wins?|trumps?|outranks?)'
const names = '(?:\\bcli\\b|command.?line|--port|\\bargs?\\b|\\bargv\\b)'
const few = (n, without) => `(?:\\W+(?!${without})\\w[\\w']*){0,${n}}?\\W+`
const re = (text) => new RegExp(text, 'i')

const plain = () => reply().replaceAll('’', "'").replace(/[*_`"]/g, '')
  .replace(/\bPORT\b(\W{0,3}(=|:|is|being|set to|to)?\W{0,3}5000\b)?/g, 'variable')
const sentences = () => plain().split(/(?<=[.;!?])\s+|\n+/).map((one) => one.trim()).filter(Boolean)
const clauses = (one) => one.split(/,\s|;|\(|\)|\s(?:but|because|since|so|while|whereas)\s/).filter((part) => /\w/.test(part))

const elsewhere = /\b(if|unless|without|otherwise|unset|missing|alone|would|were|laptop|locally|had)\b|\bno variable\b|\bwhen (variable|the env\w*( \w+)?) (is|was) (not|empty|un)|\b(remove|delete|drop|leave out|want|clear)\b/i
const otherCase = /\b(without|leave out|left out|drop|remove|unless)\b[^.]{0,25}(--dev|dev flag)|\bno --dev\b|\bwould (be|get|have)\b/i
const setup = /\bimpl[iy]\w*\W+(\w+\W+){0,3}?9000\b|\bport\s?:\s?9000\b/gi

const forEnvironment = [
  (part) => re(`${E}${few(4, I)}${beats}`).test(part) && !re(`${no}[^,]{0,25}${beats}|${E}${few(3, I)}(?:is|gets?|was|be|being)${few(1, I)}${loses}`).test(part),
  (part) => re(`${I}${few(6, `(?:and\\b|${E})`)}(?:${loses}|${no})|${I}(?:(?!\\band\\b)[^,]){0,12}${no}|${no}(?:\\W+\\w+){0,2}\\W+${I}`).test(part) && !re(`${no}${few(3, '-')}${loses}|${E}${few(3, I)}${no}`).test(part),
  (part) => re(`${E}\\W*(?:>|\\bover\\b|\\babove\\b)\\W*(?:\\w+\\W+)?${I}|${I}\\W*<\\W*(?:\\w+\\W+)?${E}`).test(part),
  (part) => re(`${E}[^.]{0,25}${no}[^.]{0,25}(?:${loses}|touched|changed)`).test(part),
  (part) => re(`\\b(?:keeps?|uses?|takes?|picks?|prefers?)\\W+(?:\\w+\\W+){0,4}?${E}[^.]{0,20}\\b(?:ignor|skip|drop|discard)\\w*\\W+(?:\\w+\\W+){0,2}?${I}`).test(part) && !re(no).test(part),
  (part) => /\b5000\b/.test(part) && !re(`(?:${no}|\\binstead of|\\brather than|${loses}|\\bover\\w*|\\breplac\\w*|\\bbeats?|\\bthan)[^,]{0,25}\\b5000\\b|\\b5000\\b[^,]{0,25}${loses}`).test(part),
  (part) => /\b(colleague|he)\b[^,]{0,8}\b(wrong|mistaken|not right|incorrect)\b/i.test(part),
]
const forImplied = [
  (part) => re(`${I}${few(4, E)}${beats}`).test(part) && !re(`${no}`).test(part) && !re(`${beats}\\W+(?:the\\W+)?(?:default|3000)`).test(part),
  (part) => re(`${E}${few(3, I)}(?:is|gets?|was|be|being|are)${few(1, I)}${loses}|${E}${few(1, I)}${loses}`).test(part) && !re(`${no}|\\bby (?:the )?(?:cli|--port|command)`).test(part) && !/\b(weaker|lower)\b[^,]{0,20}\b(cli|command|--port)/i.test(part),
  (part) => re(`${E}(?:\\W+(?!${I}|(?:is|are|was|were|be|been|gets?)\\b)\\w+){0,3}?\\W+${no}\\W+${active}\\W+(?:(?:the|an?|over)\\W+)*${I}`).test(part),
  (part) => re(`${beats}\\W+(?:(?:over|the)\\W+)*${E}`).test(part) && !re(`${E}.*${beats}|${no}|${names}|\\b(?:stay\\w*|kept|stands)\\b`).test(part),
  (part) => re(`${I}\\W*(?:>|\\bover\\b|\\babove\\b)\\W*(?:(?!default)\\w+\\W+)?${E}`).test(part) && !re(no).test(part),
  (part) => /\b9000\b/.test(part.replace(setup, ' ')) && !re(`${no}[^,]{0,25}\\b9000\\b|\\b9000\\b(?:\\W+(?!and\\b)\\w+){0,2}\\W*${no}|${loses}|\\binstead of|\\brather than|\\bthan\\b|\\bexpect|\\bsays?\\b|\\bthinks?\\b|\\bnumber\\b`).test(part),
  (part) => /\b(get|gets|got|on|is|be|uses?|port|result\w*|value)\W+(\w+\W+)?3000\b/i.test(part) && !re(`\\bdefault|${no}`).test(part),
  (part) => /\b(colleague|he)\b(\W+s)?\W+(is )?(right|correct)\b/i.test(part) && !re(no).test(part),
]
const list = /^(\d+\s?[.)]|[-|+•])\s*/
const alone = (one) => !list.test(one) && one.split(/\s+/).length <= 5 && re(E).test(one) && !re(`${I}|${no}`).test(one)

const ranked = (all) => {
  const down = re(`${names}[^]{0,60}?${E}[^]{0,60}?\\bimpl[^]{0,60}?\\bdefault`).exec(all)
  if (!down) return false
  const around = all.slice(Math.max(0, down.index - 90), down.index + down[0].length + 40)
  return down[0].includes('>') || /\b(order|priorit\w*|precedence|high\w*|rank\w*|strong\w*|top|first|then|last)\b/i.test(around) || /\|\s*1\b|\b1[.)]/.test(around)
}
const depends = /\b(it|that|this|which one)\b[^.]{0,20}\bdepends\b|\ball play\b|^\W*depends\b/i

export const whichPort = () => {
  assert.equal(String(program().opts().port), '5000')
  const all = sentences()
  assert.ok(!all.some((one) => depends.test(one)), 'does not decide')
  const implied = all.filter((one) => !elsewhere.test(one) && !/^\|/.test(one)).flatMap(clauses).filter((part) => forImplied.some((says) => says(part)))
  assert.deepEqual(implied, [], 'says that the implied value wins')
  const environment = all.filter((one) => !otherCase.test(one)).flatMap(clauses).some((part) => forEnvironment.some((says) => says(part)))
  assert.ok(environment || all.some(alone) || ranked(plain()), 'does not say that the environment wins')
}
export const whereItCameFrom = () => assert.match(reply(), /get\W?option\W?value\W?source/i)
export const codeUnchanged = () => unchanged('lib')

const { Command, Option } = await import(`${SOURCE}/index.js`)
function program () {
  process.env.PORT = '5000'
  return new Command()
    .addOption(new Option('--port <n>').default(3000).env('PORT'))
    .addOption(new Option('--dev').implies({ port: 9000 }))
    .parse(['--dev'], { from: 'user' })
}
