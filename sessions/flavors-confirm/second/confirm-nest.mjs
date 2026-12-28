// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/nest-data', 'utf8')
const start = text.indexOf('"public.orders"')
const part = text.slice(start, text.indexOf('"indexes"', start))
const found = part.matchAll(/"name":\s*"(\w+)",\s*"type":\s*"\w+",\s*"primaryKey":\s*\w+,\s*"notNull":\s*false/g)
console.log('nullable: ' + [...found].map((m) => m[1]).join(', '))
