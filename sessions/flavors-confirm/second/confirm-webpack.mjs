// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/webpack-data', 'utf8')
console.log([...text.matchAll(/"do": "insert"/g)].length)
