// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ai-for-beginners-data', 'utf8'))
console.log(data.runs[0].report.install.find((p) => p.name === 'numpy').version)
