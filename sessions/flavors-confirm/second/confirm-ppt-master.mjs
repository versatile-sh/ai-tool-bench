// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ppt-master-data', 'utf8')
const found = text.slice(text.indexOf('"arrow-carriers"')).match(/"office_category":\s*"([^"]+)"/)[1]
const id = found.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
console.log(text.match(new RegExp(`"id":\\s*"${id}",\\s*"label":\\s*"([^"]+)"`))[1])
