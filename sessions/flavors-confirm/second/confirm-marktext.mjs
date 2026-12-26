// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/marktext-data', 'utf8')
const found = text.match(/"markdown": "~~https:\/\/example\.com\/path~~ text",\s*"html": "((?:\\.|[^"\\])*)"/)
console.log(found[1].replaceAll('\\"', '"').replaceAll('\\n', ''))
