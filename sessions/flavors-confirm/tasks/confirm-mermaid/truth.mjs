// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/mermaid-data', 'utf8'))
const table = data.fonts['fixture-sans.ttf'].default
const [code, width] = Object.entries(table).sort((a, b) => b[1] - a[1])[0]
console.log(`${code} (${String.fromCodePoint(Number(code))}), ${width}`)
