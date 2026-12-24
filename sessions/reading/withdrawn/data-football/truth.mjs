// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/football-data', 'utf8'))
console.log(data.matches.filter((m) => m.team1 === 'Wolfsberger AC' && m.team2 === 'LASK').map((m) => m.time).join(' or '))
