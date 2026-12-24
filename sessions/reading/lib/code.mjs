// Shared parts of the checks of jobs that change code.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'

export const REPO = '/work/repo'
export const need = createRequire(`${REPO}/index.js`)

// Runs a script beside the finished code and returns its status and output.
export function script (text, args = [], type = 'cjs') {
  const file = `/tmp/run-${process.pid}.${type}`
  writeFileSync(file, text)
  const done = spawnSync(process.execPath, [file, ...args], { cwd: REPO, encoding: 'utf8' })
  return { status: done.status, out: done.stdout, err: done.stderr }
}

export { spawn }

const remarks = (text) => text.split('\n').filter((line) => /^\s*(\/\/|\/?\*)/.test(line)).length

// The file a person works on must still be there: its lines and its remarks, not a short copy of it.
export function kept (file) {
  const [before, after] = ['/inputs/source', REPO].map((dir) => readFileSync(`${dir}/${file}`, 'utf8'))
  const lines = [before, after].map((text) => text.split('\n').length)
  assert.ok(lines[1] >= 0.97 * lines[0], `${file} had ${lines[0]} lines and has ${lines[1]}`)
  assert.ok(remarks(after) >= 0.95 * remarks(before), `${file} had ${remarks(before)} lines of remarks and has ${remarks(after)}`)
}
