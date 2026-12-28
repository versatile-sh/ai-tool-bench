// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/docling-data', 'utf8')
const found = [...text.matchAll(/"text": "\[author: [^,]+, time: ([^\]]+)\]: ([^"]*)"/g)]
console.log(found.reduce((a, b) => (b[1] > a[1] || (b[1] === a[1] && b[2] > a[2]) ? b : a))[2])
