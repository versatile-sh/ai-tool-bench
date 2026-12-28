// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/prometheus-data', 'utf8')
console.log(text.match(/"address": "139\.162\.196\.43",[^}]*?"region": "([^"]+)"/)[1])
