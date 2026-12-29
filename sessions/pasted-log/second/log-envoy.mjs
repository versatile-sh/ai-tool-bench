// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/envoy-log')
const unit = ''
console.log(`${[...new Set(lines.filter((l) => l.includes(' /mail/')).map((l) => `${between(l, 'HTTP/1.1\" ', ' 0 ')} ${l.split('\"').at(-2)}`))].join(' and ')}${unit}`)
