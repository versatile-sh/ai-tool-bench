// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/svelte-data', 'utf8')
const mark = text.match(/"elseif":\s*true/)
console.log('x is compared to ' + text.slice(mark.index + mark[0].length).match(/"right":[\s\S]*?"value":\s*(\d+)/)[1])
