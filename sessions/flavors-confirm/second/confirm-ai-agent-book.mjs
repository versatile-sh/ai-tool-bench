// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ai-agent-book-data', 'utf8')
console.log(text.match(/"id": "b7",[^}]*?"expected_sources": \[([^\]]*)\]/)[1].match(/fp-\d+/g).join(', '))
