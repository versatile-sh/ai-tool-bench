// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/ppt-master-data', 'utf8'))
const group = data.groups.find((item) => 'chevron' in item.presets)
console.log(data.office_categories.find((item) => item.id === group.office_category).label)
