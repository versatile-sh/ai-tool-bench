// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ui-ux-pro-max-skill-data', 'utf8')
console.log(text.slice(text.indexOf('"id": "domain-icons-search"')).match(/"Icon Name": "([^"]+)"/)[1])
