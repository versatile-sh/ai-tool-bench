// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/penguins-data', 'utf8'))
console.log(data.filter((r) => r['Body Mass (g)']).sort((a, b) => b['Body Mass (g)'] - a['Body Mass (g)'])[0]['Flipper Length (mm)'] + ' mm')
