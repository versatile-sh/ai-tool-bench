// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/anything-llm-data', 'utf8')
let best = [-1, '']
let current = ''
for (const m of text.matchAll(/"id": "([^"]+)"|"cost": \{\s*"input": [\d.]+,\s*"output": ([\d.]+)/g)) {
  if (m[1]) current = m[1]
  else if (Number(m[2]) > best[0]) best = [Number(m[2]), current]
}
console.log(best[1])
