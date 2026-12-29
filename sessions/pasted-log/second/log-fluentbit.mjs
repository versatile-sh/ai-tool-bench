// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/fluentbit-log')
const unit = ''
console.log(`${new Set(lines.filter((l) => l.includes('cannot be retried')).map((l) => between(l, 'chunk ', ' cannot'))).size}${unit}`)
