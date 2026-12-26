// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/traefik-data', 'utf8')
const found = [...text.matchAll(/"([a-z]+@internal)": \{\s*"entryPoints"[\s\S]*?"priority": (\d+)/g)]
console.log(found.reduce((a, b) => (BigInt(b[2]) < BigInt(a[2]) ? b : a))[1])
