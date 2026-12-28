// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/deer-flow-data', 'utf8')
const order = []
for (const list of text.matchAll(/"keys":\s*\[([^\]]*)\]/g)) {
  for (const key of list[1].matchAll(/"(\w+)"/g)) if (!order.includes(key[1])) order.push(key[1])
}
console.log(order[order.indexOf('title') + 1])
