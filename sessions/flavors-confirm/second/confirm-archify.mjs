// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/archify-data', 'utf8')
const unescape = (s) => s.replace(/\\(?:u([0-9a-fA-F]{4})|(.))/g, (_, h, c) => (h ? String.fromCharCode(parseInt(h, 16)) : ({ n: '\n', t: '\t', r: '\r', b: '\b', f: '\f' }[c] ?? c)))
console.log(unescape(text.match(/"from"\s*:\s*"n8n_workflow"\s*,\s*"to"\s*:\s*"user"\s*,\s*"label"\s*:\s*"((?:\\.|[^"\\])*)"/)[1]))
