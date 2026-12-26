// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ragflow-data', 'utf8')
const head = text.slice(0, text.indexOf('"text": "Approved"'))
console.log([...head.matchAll(/"layout"\s*:\s*"(\w+)"/g)].at(-1)[1])
