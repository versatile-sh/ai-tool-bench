// The same answer again, from a reader of lines that shares nothing with truth.mjs.
import { read } from './lines.mjs'

const { lines, line, between, clock } = read('/work/repo/gotify-log')
const unit = ''
console.log(`${lines.map((l) => l.split('|').map((c) => c.trim())).filter((c) => c[2]?.endsWith('ms')).sort((a, b) => parseFloat(b[2]) - parseFloat(a[2]))[0][2]}${unit}`)
