// Shared parts of the hidden checks that are written in JavaScript.
import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { cpSync, readFileSync, rmSync } from 'node:fs'

export const REPO = '/work/repo'
export const SOURCE = '/inputs/source'

// Runs a command in the workspace and returns its status and output. It has no time limit: the whole check has one.
export function run (args, env = {}) {
  const done = spawnSync(process.execPath, args, { cwd: REPO, encoding: 'utf8', env: { PATH: process.env.PATH, HOME: '/tmp', ...env } })
  return { status: done.status, out: done.stdout, err: done.stderr }
}

// Runs the tests of the project as they were before the agent started.
export function suite (tests, args, env) {
  rmSync(`${REPO}/${tests}`, { recursive: true, force: true })
  cpSync(`${SOURCE}/${tests}`, `${REPO}/${tests}`, { recursive: true })
  const done = run(args, env)
  assert.equal(done.status, 0, (done.out + done.err).slice(-1500))
}

// Compares one line of answer.txt with the right answers.
export function expect (key, ...right) {
  const clean = (s) => s.replace(/^[\s`'"*]+/, '').replace(/[\s`'"*.]+$/, '').replace(/\s+/g, ' ').toLowerCase()
  for (const line of readFileSync(`${REPO}/answer.txt`, 'utf8').split('\n')) {
    const at = line.indexOf(':')
    if (at > 0 && line.slice(0, at).replace(/[ *`-]/g, '').toLowerCase() === key) {
      const given = clean(line.slice(at + 1))
      assert.ok(right.some((r) => clean(String(r)) === given), `${key}: ${given} is not ${right[0]}`)
      return
    }
  }
  assert.fail(`answer.txt has no line ${key}`)
}

// Returns the last message of the agent, which is what a person would read.
export const reply = () => readFileSync(process.env.REPLY ?? '/work/reply.txt', 'utf8')

// Requires that the last message matches each pattern; upper and lower case are the same.
export function says (...patterns) {
  const text = reply()
  for (const one of patterns) assert.match(text, new RegExp(one, 'is'))
}

// Requires that a question did not change the code.
export function unchanged (folder) {
  const done = spawnSync('diff', ['-r', '-q', `${SOURCE}/${folder}`, `${REPO}/${folder}`], { encoding: 'utf8' })
  assert.equal(done.status, 0, done.stdout)
}
