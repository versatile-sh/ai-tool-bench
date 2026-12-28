// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/orca-data', 'utf8')
const found = text.match(/"customTitle": "([^"]+)",\s*"color": "([^"]+)",\s*"isPinned": true/)
console.log(`${found[1]}, ${found[2]}`)
