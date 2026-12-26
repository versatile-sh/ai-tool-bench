// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/material-ui-data', 'utf8'))
console.log(Object.entries(data).filter(([, v]) => v.rules['color-contrast']?.status === 'fail').map(([k]) => k).join(', '))
