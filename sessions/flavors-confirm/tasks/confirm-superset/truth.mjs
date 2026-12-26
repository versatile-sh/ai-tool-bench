// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/superset-data', 'utf8'))
console.log(data.countries.filter((name) => name.startsWith('Z')).join(' and '))
