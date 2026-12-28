// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/coolify-data', 'utf8')
const at = text.match(/"recovery": \{[^}]*?"expires_at": (\d+)/)[1]
const day = new Date(Number(at) * 1000)
const two = (n) => String(n).padStart(2, '0')
console.log(`${at} (${day.getUTCFullYear()}-${two(day.getUTCMonth() + 1)}-${two(day.getUTCDate())})`)
