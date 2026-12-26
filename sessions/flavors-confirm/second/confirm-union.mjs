// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/union-data', 'utf8')
console.log(text.match(/"voting_period":\s*"(\w+)"/)[1])
