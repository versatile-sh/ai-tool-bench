// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/rea-data', 'utf8'))
console.log(data.samples.find((s) => s.name === 'icons-pe64.dll').size + ' bytes')
