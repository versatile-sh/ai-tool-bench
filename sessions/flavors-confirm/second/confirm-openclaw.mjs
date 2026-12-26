// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/openclaw-data', 'utf8')
console.log(text.match(/"google\/gemini-3\.1-pro-preview"[^}]*?"expected": "([^"]*)"/)[1])
