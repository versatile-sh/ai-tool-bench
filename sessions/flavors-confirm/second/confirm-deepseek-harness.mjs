// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/deepseek-harness-data', 'utf8')
const rows = [...text.matchAll(/"name": "(Claude [^"]+)".*?"output": (\d+(?:\.\d+)?),\s*"cache_read"/gs)]
console.log(rows.reduce((a, b) => (Number(b[2]) > Number(a[2]) ? b : a))[1])
