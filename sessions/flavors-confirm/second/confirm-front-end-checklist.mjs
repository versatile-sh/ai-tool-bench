// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/front-end-checklist-data', 'utf8')
const unescape = (s) => s.replace(/\\(?:u([0-9a-fA-F]{4})|(.))/g, (_, h, c) => (h ? String.fromCharCode(parseInt(h, 16)) : ({ n: '\n', t: '\t', r: '\r', b: '\b', f: '\f' }[c] ?? c)))
const found = []
for (const [item] of text.matchAll(/\{[^{}]*\}/g)) {
  if (/"type"\s*:\s*"article"/.test(item) && !/"featured"\s*:/.test(item)) found.push(unescape(item.match(/"url"\s*:\s*"((?:\\.|[^"\\])*)"/)[1]))
}
console.log(found.join(' and '))
