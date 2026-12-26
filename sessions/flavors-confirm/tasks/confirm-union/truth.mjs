// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/union-data', 'utf8'))
console.log(data.app_state.gov.params.voting_period)
