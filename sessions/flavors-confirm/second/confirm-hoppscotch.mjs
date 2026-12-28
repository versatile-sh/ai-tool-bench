// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/hoppscotch-data', 'utf8')
const head = text.slice(0, text.indexOf('"name": "req-v1",'))
const found = head.slice(head.lastIndexOf('"params"')).match(/"key":\s*"([^"]+)",\s*"value":\s*"([^"]+)",\s*"active":\s*false/)
console.log(`${found[1]} = ${found[2]}`)
