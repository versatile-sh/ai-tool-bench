// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/telegraf-log')
const unit = ' seconds'
console.log(`${clock(line('[outputs.http] Wrote batch')) - clock(line('Error writing to outputs.http'))}${unit}`)
