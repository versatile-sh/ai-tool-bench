// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/sbom-data', 'utf8'))
console.log(data.components.filter((c) => c.licenses.some((l) => /GPL/.test(l.license.id))).map((c) => c.name).join() || 'none')
