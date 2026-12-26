// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/hindsight-data', 'utf8'))
const provider = data.find((item) => item.id === 'llamacpp')
console.log(provider.defaultModel + ', ' + provider.defaultModelNote)
