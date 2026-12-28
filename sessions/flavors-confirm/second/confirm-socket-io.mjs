// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/socket-io-data', 'utf8')
console.log(text.match(/"max-line-length": \[\s*true,\s*(\d+)/)[1])
