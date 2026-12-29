// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/prometheus-log')
const unit = ''
console.log(`${between(line('Error reloading config'), 'job name ', '\"\\n').replace(/[^a-z]/g, '')}${unit}`)
