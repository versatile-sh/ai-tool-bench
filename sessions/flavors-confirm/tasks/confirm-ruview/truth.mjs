// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ruview-data', 'utf8'))
const best = data.marginal_gains_pp.reduce((a, b) => (b.marginal_coverage_pp > a.marginal_coverage_pp ? b : a))
console.log(`from ${best.from_n} to ${best.to_n} anchors`)
