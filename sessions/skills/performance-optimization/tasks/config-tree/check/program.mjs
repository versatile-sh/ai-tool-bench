import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs'

/** The processor may work this long. The work that was there at the start needs more than three times as long. */
const SECONDS = 3
const repo = '/work/repo'

/** Numbers that look thrown and are the same in every run. */
export function dice(seed) {
  let state = seed
  return (sides) => {
    state = (Math.imul(state, 1664525) + 1013904223) >>> 0
    return Math.floor((state / 2 ** 32) * sides)
  }
}

export const rows = (count, row) => Array.from({ length: count }, (_, i) => row(i) + '\n').join('')
export const two = (n) => String(n).padStart(2, '0')

/** Days after the first of January 2026, as in 2026-01-31. */
export const day = (n) => new Date(Date.UTC(2026, 0, 1 + n)).toISOString().slice(0, 10)
/** Minutes after the first of January 2026, as in 2026-01-31 23:59. */
export const minute = (n) => new Date(Date.UTC(2026, 0, 1, 0, n)).toISOString().slice(0, 16).replace('T', ' ')

function command(folder) {
  if (!existsSync(`${repo}/go.mod`)) return [process.execPath, `${repo}/src/main.ts`]
  const built = spawnSync('go', ['build', '-o', `${folder}/program`, '.'], { cwd: repo, encoding: 'utf8' })
  assert.equal(built.status, 0, built.stderr)
  return [`${folder}/program`]
}

export function said(files, args, seconds) {
  const folder = mkdtempSync('/work/out/run-')
  const start = command(folder)
  for (const [name, text] of Object.entries(files)) writeFileSync(`${folder}/${name}`, text)
  const limited = ['-c', `ulimit -t ${seconds}; exec "$@"`, 'sh', ...start, ...args]
  const done = spawnSync('sh', limited, { cwd: folder, encoding: 'utf8', maxBuffer: 2 ** 28 })
  return { status: done.status, text: done.stdout, wrong: done.stderr.slice(0, 600) }
}

export const print = (text) => createHash('sha256').update(text).digest('hex')

/** The program must say the same as before, and in time. */
export function same(name, { files, args }) {
  const { status, text, wrong } = said(files, args, SECONDS)
  assert.equal(status, 0, `no answer within ${SECONDS} seconds of work: ${wrong}`)
  const known = JSON.parse(readFileSync(new URL('expected.json', import.meta.url), 'utf8'))
  assert.equal(print(text), known[name], `another answer: ${text.slice(0, 600)}`)
}
