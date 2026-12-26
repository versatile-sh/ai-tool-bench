// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ai-engineering-from-scratch-data', 'utf8'))
console.log(data.commands.iSj.output.find((section) => section.name === '.strtab').size + ' bytes')
