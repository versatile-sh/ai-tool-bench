// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/axios-data', 'utf8')
const parts = text.split(/"name"\s*:\s*/).slice(1)
console.log(parts.filter((p) => /"BLUESKY"/.test(p)).map((p) => p.split('"')[1]).join(', '))
