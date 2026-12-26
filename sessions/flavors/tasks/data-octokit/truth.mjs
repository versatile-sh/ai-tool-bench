// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/github-api-data', 'utf8'))
console.log(data.findLast((r) => r.method === 'patch').response.color)
