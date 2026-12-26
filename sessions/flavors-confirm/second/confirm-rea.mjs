// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/rea-data', 'utf8')
console.log(text.match(/"name": "icons-pe64\.dll",\s*"format": "[^"]+",\s*"size": (\d+)/)[1] + ' bytes')
