// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/vllm-data', 'utf8')
console.log([...text.matchAll(/"unit"\s*:\s*"ms"/g)].length)
