// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/hoppscotch-data', 'utf8'))
const param = data.requests.find((request) => request.name === 'req-v1').params.find((item) => !item.active)
console.log(param.key + ' = ' + param.value)
