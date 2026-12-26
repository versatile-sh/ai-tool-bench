// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/paperclip-data', 'utf8')
console.log([...text.matchAll(/"runTerminalState"\s*:\s*"(\w+)"/g)].at(-1)[1])
