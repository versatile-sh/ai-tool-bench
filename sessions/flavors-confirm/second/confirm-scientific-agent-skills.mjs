// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/scientific-agent-skills-data', 'utf8')
const head = text.slice(0, text.indexOf('"infores:dgidb", "resource_role": "primary'))
console.log([...head.matchAll(/"(kg-[\w-]+)": \{/g)].at(-1)[1])
