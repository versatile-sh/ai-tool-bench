// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/storybook-data', 'utf8')
console.log(text.slice(text.indexOf('"variant": {')).match(/"defaultValue"\s*:\s*\{\s*"value"\s*:\s*"\\"(\w+)\\""/)[1])
