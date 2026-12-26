// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/superset-data', 'utf8')
console.log([...text.matchAll(/"(Z[^"]*)"/g)].map((m) => m[1]).join(' and '))
