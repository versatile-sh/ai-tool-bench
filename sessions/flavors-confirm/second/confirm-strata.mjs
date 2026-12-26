// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/strata-data', 'utf8')
console.log(text.match(/"prompt_tokens": 4214,[^}]*?"decode_tok_s": ([\d.]+)/)[1])
