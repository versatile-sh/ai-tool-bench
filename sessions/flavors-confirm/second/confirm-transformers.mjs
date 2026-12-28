// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/transformers-data', 'utf8')
const part = text.slice(text.indexOf('"Chinese"'))
const starts = [...part.matchAll(/"start_time": ([\d.]+)/g)].map((m) => Number(m[1]))
const ends = [...part.matchAll(/"end_time": ([\d.]+)/g)].map((m) => Number(m[1]))
const spoken = starts.reduce((sum, s, i) => sum + ends[i] - s, 0)
console.log((ends.at(-1) - starts[0] - spoken).toFixed(2) + ' s')
