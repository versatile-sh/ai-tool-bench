// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/scientific-agent-skills-data', 'utf8'))
const hit = Object.entries(data.message.knowledge_graph.edges).find(([, e]) => e.sources.some((s) => s.resource_id === 'infores:dgidb' && s.resource_role === 'primary_knowledge_source'))
console.log(hit[0])
