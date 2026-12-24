// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/trivy-data', 'utf8'))
console.log(data.Results.flatMap((r) => r.Vulnerabilities ?? [])[0].FixedVersion)
