// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/deer-flow-data', 'utf8'))
const seen = new Set()
const added = []
for (const event of data.events) for (const key of event.keys ?? []) if (!seen.has(key)) { seen.add(key); added.push(key) }
console.log(added[added.indexOf('title') + 1])
