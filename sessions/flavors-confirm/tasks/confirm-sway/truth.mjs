// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/sway-data', 'utf8'))
const d = [...data.params.diagnostics].sort((a, b) => b.range.start.line - a.range.start.line)[0]
console.log(`${d.message} line ${d.range.start.line}`)
