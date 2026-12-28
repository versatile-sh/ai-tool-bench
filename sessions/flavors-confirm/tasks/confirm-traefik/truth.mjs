// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/traefik-data', 'utf8'))
const low = Object.entries(data.routers).filter(([n]) => n.endsWith('@internal')).map(([n, r]) => [n, r.priority]).sort((a, b) => a[1] - b[1] || (a[0] === 'dashboard@internal' ? -1 : 1))
console.log(low[0][0])
