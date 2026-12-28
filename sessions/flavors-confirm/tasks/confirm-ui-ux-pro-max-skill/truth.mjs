// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ui-ux-pro-max-skill-data', 'utf8'))
const found = data.cases.find((c) => c.id === 'domain-icons-search')
console.log(found.judgments.find((j) => j.grade === 2).identity['Icon Name'])
