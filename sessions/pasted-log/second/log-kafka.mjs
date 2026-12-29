// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/kafka-log')
const unit = ''
console.log(`${line('Shutdown complete. (kafka.log.LogManager)').slice(12, 24)}${unit}`)
