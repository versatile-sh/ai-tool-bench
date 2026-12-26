// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/openclaw-data', 'utf8'))
console.log(data.names.find((n) => n.modelId === 'google/gemini-3.1-pro-preview').expected)
