// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/daily-stock-analysis-data', 'utf8'))
const found = data.find((item) => (item.provided_context.tool_failures ?? []).includes('risk_check'))
console.log(found.forbidden_claims.join(', '))
