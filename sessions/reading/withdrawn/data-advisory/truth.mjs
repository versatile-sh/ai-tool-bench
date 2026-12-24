// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/advisory-data', 'utf8'))
console.log(data.affected.flatMap((a) => a.ranges ?? []).find((r) => r.events[0].introduced === '1.11.0').events[1].fixed)
