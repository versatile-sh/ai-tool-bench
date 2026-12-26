// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/impeccable-data', 'utf8')
const rows = text.matchAll(/"id": "([^"]+)",\s*"familyId": "[^"]+",\s*"wellTier": "[^"]+",\s*"status": "rejected",[^}]*?"rating": 1\b/g)
console.log([...rows].map((m) => m[1]).join(', '))
