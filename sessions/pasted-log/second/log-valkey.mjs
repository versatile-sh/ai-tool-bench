// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/valkey-log')
const unit = ''
console.log(`${between(line('Trying a partial resynchronization'), '(request ', ':')}${unit}`)
