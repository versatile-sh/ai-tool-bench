// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/freecodecamp-data', 'utf8')
const found = [...text.matchAll(/"value": "--quiz--"/g)][1]
console.log('line ' + text.slice(found.index + found[0].length).match(/"line": (\d+)/)[1])
