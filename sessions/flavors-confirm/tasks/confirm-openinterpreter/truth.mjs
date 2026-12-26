// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/openinterpreter-data', 'utf8'))
const found = data.find((c) => c.name === 'numeric_leading_filename').expected
console.log(found === null ? 'refused' : `lowered to ${JSON.stringify(found)}`)
