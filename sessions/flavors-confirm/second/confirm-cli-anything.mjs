// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/cli-anything-data', 'utf8')
const changes = [...text.matchAll(/"value":\s*"([+-][\d.]+)% vs/g)].map((m) => Number(m[1]))
if (changes.length !== 4) throw new Error('expected four values')
console.log((changes.reduce((a, b) => a + b, 0) / 4).toFixed(1) + '%')
