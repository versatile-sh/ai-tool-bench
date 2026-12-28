// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/chrome-versions-data', 'utf8'))
console.log(data.versions.find((v) => v.version === '117.0.5867.0').revision)
