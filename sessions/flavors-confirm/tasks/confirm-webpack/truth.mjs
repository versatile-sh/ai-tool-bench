// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/webpack-data', 'utf8'))
console.log(data.filter((o) => (o.visit?.at ?? []).some((a) => a.do === 'insert')).length)
