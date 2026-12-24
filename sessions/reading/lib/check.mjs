// Runs the hidden check of one job: the free answer against answer.json, or every export of check.mjs in its own process.
// Nothing here has a time limit. The recorder stops the whole check, and then it says nothing about the work.
import { spawnSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { says } from './says.mjs'

const PASSED = 42
const ANSWER = '/inputs/check/answer.json'
const CHECKS = '/inputs/check/check.mjs'
const only = process.argv[2]

if (only) {
  await (await import(CHECKS))[only]()
  process.exit(PASSED)
}
if (existsSync(ANSWER)) {
  const right = says(readFileSync(process.env.REPLY, 'utf8'), JSON.parse(readFileSync(ANSWER, 'utf8')))
  console.log(`${right ? 'PASS' : 'FAIL'} right answer`)
}
if (existsSync(CHECKS)) {
  for (const name of Object.keys(await import(CHECKS))) {
    const done = spawnSync(process.execPath, [fileURLToPath(import.meta.url), name], { encoding: 'utf8' })
    console.log((done.status === PASSED ? 'PASS ' : 'FAIL ') + name.replace(/[A-Z]/g, (c) => ' ' + c.toLowerCase()))
    if (done.status !== PASSED) console.log((done.stdout + done.stderr).trimEnd().split('\n').slice(0, 12).map((l) => '    ' + l).join('\n'))
  }
}
