// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/last30days-skill-data', 'utf8'))
const comments = data[1].data.children.filter((child) => child.kind === 't1')
console.log('total ' + comments.reduce((sum, child) => sum + child.data.score, 0))
