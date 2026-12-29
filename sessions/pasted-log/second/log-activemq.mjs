// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/activemq-log')
const unit = ''
console.log(`${between(line('127.0.0.1:42284', 'failed'), 'failed: ', ' |')}${unit}`)
