// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/tech-interview-handbook-data', 'utf8')
console.log(text.match(/"valid-parentheses": "([^"]+)"/)[1])
