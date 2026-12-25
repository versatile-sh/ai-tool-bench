// Waits until ai-memory has written down the earlier session, and compares its store with the recording: every request of the
// person with its whole text, one result for each command, and one note for the next session.
//
//   node stored.mjs <folder with the recording>
import { execFileSync } from 'node:child_process'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { DatabaseSync } from 'node:sqlite'
import { recorded } from './play.mjs'

const ask = (...args) => JSON.parse(execFileSync('ai-memory', args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }))
const old = recorded(process.argv[2])
let status, before
for (let look = 0; look < 300; look++) {
  before = status?.counts.observations
  status = ask('status', '--json')
  if (status.spool.pending === 0 && status.derived.latest_pages_missing_embeddings === 0 && status.counts.observations === before) break
  await new Promise((resolve) => setTimeout(resolve, 200))
}
const store = new DatabaseSync(join(homedir(), '.local/share/ai-memory/db/memory.sqlite'), { readOnly: true })
const kept = store.prepare('select kind, body from observations').all()
const said = kept.filter((one) => one.kind === 'user-prompt').map((one) => one.body.trim())
const bad = old.asks.filter((text) => !said.includes(text.trim())).map((text) => `the store has not this request: ${text}`)
const results = kept.filter((one) => one.kind.startsWith('post-tool-use')).length
if (results !== old.results.size) bad.push(`the store has ${results} results of tools, and there were ${old.results.size}`)
let notes = 0
try {
  notes = ask('handoffs', '--json').length
} catch {
  bad.push('the store does not know this project')
}
if (notes !== 1) bad.push(`${notes} notes wait for the next session`)
for (const text of bad) console.log(text)
console.log(`stored ${said.length} requests, ${results} results of tools and ${kept.length} events in all`)
process.exit(bad.length > 0 ? 1 : 0)
