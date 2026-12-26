// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/archify-data', 'utf8'))
console.log(data.connections.find((c) => c.from === 'n8n_workflow' && c.to === 'user').label)
