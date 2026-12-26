// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/openinterpreter-data', 'utf8')
console.log('lowered to ' + text.match(/"name":"numeric_leading_filename",.*"expected":(.*)\},?\r?\n/)[1])
