// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/unsloth-data', 'utf8'))
const [name, layout] = Object.entries(data).sort((a, b) => b[1].num_hidden_layers - a[1].num_hidden_layers)[0]
console.log(name + ' with ' + layout.num_hidden_layers + ' layers')
