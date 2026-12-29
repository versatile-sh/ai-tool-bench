// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/etcd-log')
const unit = ''
console.log(`${JSON.parse(line('stepped down to follower')).ts}${unit}`)
