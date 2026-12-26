// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/svelte-data', 'utf8'))
const branch = data.fragment.nodes[0].alternate.nodes[0]
console.log('x is compared to ' + branch.test.right.value)
