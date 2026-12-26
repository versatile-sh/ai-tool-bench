// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/unsloth-data', 'utf8')
const names = [...text.matchAll(/"(nvidia\/[^"]+)": \{/g)]
const rows = names.map((m, i) => [Number(text.slice(m.index, names[i + 1]?.index).match(/"num_hidden_layers":\s*(\d+)/)[1]), m[1]])
const [layers, name] = rows.sort((a, b) => b[0] - a[0] || (a[1] < b[1] ? 1 : -1))[0]
console.log(`${name} with ${layers} layers`)
