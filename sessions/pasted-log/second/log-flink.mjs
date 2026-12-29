// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/flink-log')
const unit = ' seconds'
console.log(`${(clock(line('Job CarTop', 'e398a7215', 'to CANCELED.')) - clock(line('Job CarTop', 'e398a7215', 'to RUNNING.'))).toFixed(3)}${unit}`)
