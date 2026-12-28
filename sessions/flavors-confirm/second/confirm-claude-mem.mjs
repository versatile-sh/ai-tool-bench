// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/claude-mem-data', 'utf8')
console.log(text.match(/"cosineThreshold"\s*:\s*([0-9.]+)/)[1])
