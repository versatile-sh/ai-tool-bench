// Computes the answer from the plain log itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const log = readFileSync('/work/repo/influxdb-log', 'utf8').replace(/\x1b\[[0-9;]*m/g, '')
const one = (find) => log.match(find)?.[1] ?? 'nothing found'
const all = (find) => [...log.matchAll(find)].map((m) => m.slice(1).join(' '))
const count = (find) => [...log.matchAll(find)].length
const seconds = (clock) => clock.replace(',', '.').split(':').reduce((sum, part) => sum * 60 + Number(part), 0)

const unit = ''
console.log(`${one(/error=\"(bucket \\\"\w+\\\" not found)\"[^\n]*\n[^\n]*\/api\/v2\/query [^\n]*status_code=404/).replaceAll('\\', '')}${unit}`)
