// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/cassandra-log')
const unit = ''
console.log(`${between(line('Compacting (', '/system_schema/tables-'), 'Compacting (', ')')}${unit}`)
