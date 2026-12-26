// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/deepseek-harness-data', 'utf8'))
console.log(Object.values(data.models).sort((a, b) => b.cost.output - a.cost.output)[0].name)
