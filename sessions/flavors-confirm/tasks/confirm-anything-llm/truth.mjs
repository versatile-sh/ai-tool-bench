// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/anything-llm-data', 'utf8'))
const rows = Object.entries(data).flatMap(([p, v]) => Object.values(v.models).map((m) => [p, m.id, m.cost?.output ?? -1]))
const [p, id, out] = rows.sort((a, b) => b[2] - a[2])[0]
console.log(`${id} on ${p} (${out})`)
