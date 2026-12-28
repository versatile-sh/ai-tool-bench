// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/front-end-checklist-data', 'utf8'))
console.log(data.mentions.filter((item) => item.type === 'article' && !item.featured).map((item) => item.url).join(' and '))
