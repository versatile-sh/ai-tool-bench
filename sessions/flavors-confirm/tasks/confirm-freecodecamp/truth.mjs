// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/freecodecamp-data', 'utf8'))
const found = data.children.filter((n) => n.type === 'heading' && n.children[0].value === '--quiz--')
console.log('line ' + found[1].position.start.line)
