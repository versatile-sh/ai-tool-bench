// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/langflow-data', 'utf8'))
const node = data.data.nodes.find((n) => n.id.startsWith('ChatOpenAI'))
console.log(node.data.node.template.temperature.value)
