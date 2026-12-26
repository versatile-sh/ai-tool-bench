// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/mermaid-data', 'utf8')
const start = text.indexOf('"fixture-sans.ttf"')
const part = text.slice(start, text.indexOf('"unitsPerEm"', start))
const pairs = [...part.matchAll(/"(\d+)"\s*:\s*(\d+)/g)].map((m) => [Number(m[2]), Number(m[1])])
const [width, code] = pairs.sort((a, b) => b[0] - a[0] || b[1] - a[1])[0]
console.log(`${code} (${String.fromCodePoint(code)}), ${width}`)
