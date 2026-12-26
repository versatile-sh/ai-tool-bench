// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/codex-data', 'utf8')
const body = text.match(/"required": \[([^\]]*)\],\s*"not"/)[1]
console.log([...body.matchAll(/"(\w+)"/g)].map((m) => m[1]).join(', '))
