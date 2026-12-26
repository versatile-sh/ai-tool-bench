// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/prometheus-data', 'utf8'))
console.log(data.data.find((a) => a.address === '139.162.196.43').region)
