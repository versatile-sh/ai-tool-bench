// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/hindsight-data', 'utf8')
const line = text.split('\n').find((row) => row.includes('"llamacpp"'))
console.log(`${line.match(/"defaultModel": "([^"]+)"/)[1]}, ${line.match(/"defaultModelNote": "([^"]+)"/)[1]}`)
