// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/vllm-data', 'utf8'))
console.log(data.panels.filter((p) => p.fieldConfig?.defaults?.unit === 'ms').length)
