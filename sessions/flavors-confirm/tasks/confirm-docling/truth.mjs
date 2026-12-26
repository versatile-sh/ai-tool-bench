// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/docling-data', 'utf8'))
const ids = data.groups.filter((g) => g.name.startsWith('comment-slide3-')).flatMap((g) => g.children)
const last = ids.map((c) => data.texts[Number(c.$ref.split('/').pop())].text).sort((a, b) => a.split('time: ')[1].localeCompare(b.split('time: ')[1])).at(-1)
console.log(last.split(']: ')[1])
