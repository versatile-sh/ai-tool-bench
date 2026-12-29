// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/registry-log')
const unit = ''
console.log(`${between(line('PUT', '/manifests/4.2.1', 'level=error'), 'err.message=\"', '\"')}${unit}`)
