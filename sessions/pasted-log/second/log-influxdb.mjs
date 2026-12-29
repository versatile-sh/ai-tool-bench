// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/influxdb-log')
const unit = ''
console.log(`${between(lines[lines.findIndex((l) => l.includes('/api/v2/query') && l.includes('status_code=404')) - 1], 'error=\"', '\" took').split('\\').join('')}${unit}`)
