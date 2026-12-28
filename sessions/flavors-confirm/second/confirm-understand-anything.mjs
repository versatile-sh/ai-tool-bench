// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/understand-anything-data', 'utf8')
const found = [...text.matchAll(/"(scan|imports|batching|structure)"\s*:\s*\{\s*"status"\s*:\s*"\w+"\s*,\s*"durationMs"\s*:\s*([0-9.]+)/g)]
console.log(found.reduce((a, b) => (Number(b[2]) > Number(a[2]) ? b : a))[1])
