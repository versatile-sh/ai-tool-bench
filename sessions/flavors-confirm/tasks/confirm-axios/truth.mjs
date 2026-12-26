// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/axios-data', 'utf8'))
console.log(data.filter((p) => p.socialLinks.some((l) => l.type === 'BLUESKY')).map((p) => p.name).join(', '))
