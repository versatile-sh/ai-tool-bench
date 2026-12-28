// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ladybird-data', 'utf8')
const unescape = (s) => s.replace(/\\(?:u([0-9a-fA-F]{4})|(.))/g, (_, h, c) => (h ? String.fromCharCode(parseInt(h, 16)) : ({ n: '\n', t: '\t', r: '\r', b: '\b', f: '\f' }[c] ?? c)))
const tail = text.slice(text.indexOf('"input": "text/html;charset=();charset=GBK"'))
console.log(unescape(tail.match(/"output":\s*"((?:\\.|[^"\\])*)"/)[1]))
