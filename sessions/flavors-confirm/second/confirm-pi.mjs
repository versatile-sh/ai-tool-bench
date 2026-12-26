// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/pi-data', 'utf8')
console.log(text.slice(text.indexOf('reverse order')).match(/"data":\s*"([^"]*)"/)[1])
