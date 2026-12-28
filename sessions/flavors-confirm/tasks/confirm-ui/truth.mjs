// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ui-data', 'utf8'))
const { light, dark } = data.inlineColors
console.log(`${light.primary} -> ${dark.primary}`)
