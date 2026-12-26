// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/socket-io-data', 'utf8'))
console.log(data.rules['max-line-length'][1])
