// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/couchdb-log')
const unit = ' ms'
console.log(`${line('POST /_replicate', ' 500 ').trim().split(' ').at(-1)}${unit}`)
