// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/last30days-skill-data', 'utf8')
let total = 0
for (const part of text.split('"kind": "t1"').slice(1)) total += Number(part.match(/"score":\s*(\d+)/)[1])
console.log(`total ${total}`)
