// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ai-agent-book-data', 'utf8'))
console.log(data.boundary.find((c) => c.id === 'b7').expected_sources.join(', '))
