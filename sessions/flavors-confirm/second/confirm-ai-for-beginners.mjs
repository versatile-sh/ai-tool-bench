// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/ai-for-beginners-data', 'utf8')
console.log(text.match(/numpy-(\d+(?:\.\d+)+)-cp\d+/)[1])
