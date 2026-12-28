// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/orca-data', 'utf8'))
const tab = data.flatMap((s) => s?.layout?.tabs ?? []).find((t) => t.isPinned)
console.log(`${tab.customTitle}, ${tab.color}`)
