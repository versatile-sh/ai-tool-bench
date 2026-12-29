// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/nats-log')
const unit = ' seconds'
console.log(`${(clock(line('cid:16 ', 'connection closed: Stale Connection')) - clock(line('cid:16 ', 'Client connection created'))).toFixed(3)}${unit}`)
