// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/authelia-log')
const unit = ' seconds'
console.log(`${clock(line('Unsuccessful', 'bo', 'banned until')) - clock(line('Unsuccessful', 'bo'))}${unit}`)
