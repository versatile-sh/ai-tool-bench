// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ruview-data', 'utf8')
const cov = [...text.matchAll(/"n_anchors"\s*:\s*(\d+)\s*,\s*"coverage"\s*:\s*([0-9.]+)/g)].map((m) => [Number(m[1]), Number(m[2])])
let best = [cov[0], cov[1]]
for (let i = 1; i + 1 < cov.length; i++) if (cov[i + 1][1] - cov[i][1] > best[1][1] - best[0][1]) best = [cov[i], cov[i + 1]]
console.log(`from ${best[0][0]} to ${best[1][0]} anchors`)
