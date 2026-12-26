// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/strata-data', 'utf8'))
console.log(data.metrics_after.requests.find((r) => r.prompt_tokens === 4214).decode_tok_s.toFixed(1))
