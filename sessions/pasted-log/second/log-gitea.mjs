// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/gitea-log')
const unit = ''
console.log(`${between(line('completed DELETE', '/ada/till '), ' for ', ',')}${unit}`)
