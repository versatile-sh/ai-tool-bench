// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/supabase-data', 'utf8')
console.log(text.match(/"name"\s*:\s*"Slovenia"\s*,\s*"phone_code"\s*:\s*"([^"]*)"/)[1])
