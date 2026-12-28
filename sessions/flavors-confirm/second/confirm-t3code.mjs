// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/t3code-data', 'utf8')
console.log(text.match(/"usageHistoryRetentionDays"\s*:\s*\{\s*"value"\s*:\s*(\d+)/)[1])
