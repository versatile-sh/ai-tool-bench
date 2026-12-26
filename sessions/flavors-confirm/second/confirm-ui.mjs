// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ui-data', 'utf8')
const [light, dark] = [...text.matchAll(/"primary": "(zinc-\d+)"/g)].map((m) => m[1])
console.log(light + ' -> ' + dark)
