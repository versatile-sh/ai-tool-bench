// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/daily-stock-analysis-data', 'utf8')
const unescape = (s) => s.replace(/\\(?:u([0-9a-fA-F]{4})|(.))/g, (_, h, c) => (h ? String.fromCharCode(parseInt(h, 16)) : ({ n: '\n', t: '\t', r: '\r', b: '\b', f: '\f' }[c] ?? c)))
const tail = text.slice(text.indexOf('"empty_news_and_failed_risk_check"'))
const body = tail.match(/"forbidden_claims":\s*\[((?:\s*"(?:\\.|[^"\\])*"\s*,?)*)\s*\]/)[1]
console.log([...body.matchAll(/"((?:\\.|[^"\\])*)"/g)].map((m) => unescape(m[1])).join(', '))
