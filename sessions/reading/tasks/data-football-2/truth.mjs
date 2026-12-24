// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/football-data', 'utf8'))
const found = data.matches.filter((m) => m.team1.includes('Cambuur') && m.team2.includes('Feyenoord'))
console.log(found.map((m) => m.score.ht.join(':')).join(' or '))
