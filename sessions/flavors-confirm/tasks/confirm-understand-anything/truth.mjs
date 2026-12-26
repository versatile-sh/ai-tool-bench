// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/understand-anything-data', 'utf8'))
console.log(Object.entries(data.stages).sort((a, b) => b[1].durationMs - a[1].durationMs)[0][0])
