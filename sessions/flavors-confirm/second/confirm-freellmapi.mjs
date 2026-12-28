// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/freellmapi-data', 'utf8')
const m = text.match(/"id":"goose"[^}]*?"protocol":"([^"]+)"[^}]*?"command":"([^"]+)"/)
console.log(m[1] + ', ' + m[2])
