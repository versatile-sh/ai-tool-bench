// Computes the answer from the data itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const data = JSON.parse(readFileSync('/work/repo/coolify-data', 'utf8'))
const at = data.data.object.after_expiration.recovery.expires_at
console.log(`${at} (${new Date(at * 1000).toISOString().slice(0, 10)})`)
