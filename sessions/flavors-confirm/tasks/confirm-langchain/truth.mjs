// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/langchain-data', 'utf8'))
console.log(data.paths['/calculator/{operation}/{a}/{b}'].get.parameters.find((p) => p.name === 'operation').schema.enum.join(', '))
