// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/sway-data', 'utf8')
const found = [...text.matchAll(/"message": "([^"]*)",\s*"range": \{\s*"end": \{[^}]*\},\s*"start": \{\s*"character": \d+,\s*"line": (\d+)/g)]
const last = found.reduce((a, b) => (Number(b[2]) > Number(a[2]) ? b : a))
console.log(last[1] + ' line ' + last[2])
