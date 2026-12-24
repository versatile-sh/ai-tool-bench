// Runs every exported function of a file in a process of its own and prints PASS or FAIL for each.
// Nothing here has a time limit. The recorder stops the whole check, and then it says nothing about the work.
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const PASSED = 42
const [path, only] = process.argv.slice(2)
const checks = await import(path)

if (only) {
  await checks[only]()
  process.exit(PASSED)
}
for (const name of Object.keys(checks)) {
  const title = name.replace(/[A-Z]/g, (c) => ' ' + c.toLowerCase())
  const done = spawnSync(process.execPath, [fileURLToPath(import.meta.url), path, name], {
    encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe']
  })
  console.log((done.status === PASSED ? 'PASS ' : 'FAIL ') + title)
  if (done.status !== PASSED) {
    for (const line of (done.stdout + done.stderr).trimEnd().split('\n').slice(0, 12)) console.log('    ' + line)
  }
}
