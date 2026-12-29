// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/traefik-log')
const unit = ''
console.log(`${lines.filter((l) => l.startsWith('127.0.0.1 - - [') && l.split('\" ')[1]?.startsWith('502')).length}${unit}`)
