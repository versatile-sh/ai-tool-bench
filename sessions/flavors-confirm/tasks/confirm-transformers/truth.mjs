// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/transformers-data', 'utf8'))
const words = data.find((c) => c.language === 'Chinese').time_stamps
console.log(words.slice(1).reduce((sum, w, i) => sum + w.start_time - words[i].end_time, 0).toFixed(2) + ' s')
