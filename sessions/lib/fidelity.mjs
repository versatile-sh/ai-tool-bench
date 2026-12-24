import { readFileSync } from 'node:fs'

const word = '\\p{L}\\p{N}_'
const outside = {
  w: `[${word}]`, W: `[^${word}]`, d: '\\p{Nd}', D: '\\P{Nd}',
  b: `(?:(?<=[${word}])(?![${word}])|(?<![${word}])(?=[${word}]))`,
}
const inside = { w: word, d: '\\p{Nd}' }
const alike = 'sSntrf'

function translate(pattern) {
  let flags = 'iu', out = '', set = false
  const rest = pattern.replace(/^\(\?([ims]+)\)/, (_, more) => {
    flags += more.replaceAll('i', '')
    return ''
  })
  const letters = [...rest]
  for (let i = 0; i < letters.length; i++) {
    let c = letters[i]
    if (c !== '\\') {
      set = c === '[' || (set && c !== ']')
      out += c
      continue
    }
    c = letters[++i]
    const special = (set ? inside : outside)[c]
    if (special) out += special
    else if (alike.includes(c) || '^$\\.*+?()[]{}|/'.includes(c) || (set && c === '-')) out += '\\' + c
    else if (/[\p{L}\p{N}]/u.test(c)) throw new Error(`the pattern ${pattern} uses \\${c}, which has no translation`)
    else out += c
  }
  return new RegExp(out, flags)
}

const { cases } = JSON.parse(readFileSync('/inputs/caveman/evals/prompts/fidelity.json', 'utf8'))
const { checks } = cases.find((c) => c.id === process.env.TASK)
const reply = readFileSync('/work/reply.txt', 'utf8')
const found = (pattern) => translate(pattern).test(reply)
const failures = [
  ...(checks.must_include ?? []).filter((p) => !found(p)).map((p) => `missing /${p}/`),
  ...(checks.must_not_include ?? []).filter(found).map((p) => `forbidden /${p}/`),
]
console.log([failures.length ? 'FAIL facts' : 'PASS facts', ...failures.map((f) => '    ' + f)].join('\n'))
