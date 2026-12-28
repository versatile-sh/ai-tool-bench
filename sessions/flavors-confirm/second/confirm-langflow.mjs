// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/langflow-data', 'utf8')
console.log(text.match(/"temperature":\s*\{[^{}]*?"value":\s*"?([\d.]+)/)[1])
