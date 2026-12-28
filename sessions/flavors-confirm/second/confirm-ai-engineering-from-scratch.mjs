// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ai-engineering-from-scratch-data', 'utf8')
console.log(text.slice(text.indexOf('".strtab"')).match(/"size":\s*(\d+)/)[1] + ' bytes')
