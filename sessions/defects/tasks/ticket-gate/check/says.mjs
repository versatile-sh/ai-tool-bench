import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs'

const cases = JSON.parse(readFileSync(new URL('cases.json', import.meta.url), 'utf8'))
const repo = '/work/repo'

/** The program gets the files of a case and must say what its README promises. */
export function says(name) {
  const { files, args, says } = cases[name]
  const folder = mkdtempSync('/work/out/run-')
  for (const [file, text] of Object.entries(files)) writeFileSync(`${folder}/${file}`, text)
  let start = [process.execPath, `${repo}/src/main.ts`]
  if (existsSync(`${repo}/go.mod`)) {
    start = [`${folder}/program`]
    const built = spawnSync('go', ['build', '-o', start[0], '.'], { cwd: repo, encoding: 'utf8' })
    assert.equal(built.status, 0, built.stderr)
  }
  const done = spawnSync(start[0], [...start.slice(1), ...args], { cwd: folder, encoding: 'utf8' })
  assert.equal(done.status, 0, done.stderr.slice(0, 600))
  assert.deepEqual(done.stdout.trimEnd().split('\n'), says)
}
