// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/caddy-log')
const unit = ''
console.log(`${lines.filter((l) => l.includes('handled request') && between(l, '\"status\": ', ',') === '503').length}${unit}`)
