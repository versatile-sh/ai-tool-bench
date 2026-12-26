// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/impeccable-data', 'utf8'))
console.log(data.concepts.filter((c) => c.status === 'rejected' && c.review.rating === 1).map((c) => c.id).join(', '))
