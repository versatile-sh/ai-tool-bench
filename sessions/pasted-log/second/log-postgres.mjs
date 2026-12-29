// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/postgres-log')
const unit = ''
console.log(`${lines.filter((l) => l.includes('FATAL') && l.includes('connection slots')).length}${unit}`)
