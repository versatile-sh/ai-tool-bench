import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'

const cases = JSON.parse(readFileSync(new URL('cases.json', import.meta.url), 'utf8'))

/** The program gets the lines of a case and must say what its README promises. */
export function says(name) {
  const file = `/work/out/${process.pid}.jsonl`
  writeFileSync(file, cases[name].lines.map((line) => line + '\n').join(''))
  const done = spawnSync(process.execPath, ['/work/repo/src/main.ts', file], { cwd: '/work/repo', encoding: 'utf8' })
  assert.equal(done.status, 0, done.stderr.slice(0, 600))
  assert.deepEqual(done.stdout.trimEnd().split('\n'), cases[name].says)
}
