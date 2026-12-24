import assert from 'node:assert/strict'
import { kept, need, REPO } from '/inputs/lib/code.mjs'

const inc = need(`${REPO}/functions/inc.js`)
const SemVer = need(`${REPO}/classes/semver.js`)

export function takesTheNewWord () {
  assert.equal(inc('1.2.3', 'hotfix'), '1.2.4')
  assert.equal(inc('1.2.3-beta.1', 'hotfix'), '1.2.3')
  assert.equal(new SemVer('0.0.9').inc('hotfix').version, '0.0.10')
}

export function nothingElseBroke () {
  const known = { major: '2.0.0', minor: '1.3.0', patch: '1.2.4', premajor: '2.0.0-0', preminor: '1.3.0-0', prepatch: '1.2.4-0', prerelease: '1.2.4-0' }
  for (const [word, want] of Object.entries(known)) assert.equal(inc('1.2.3', word), want)
  assert.equal(inc('1.2.3', 'nonsense'), null)
  assert.equal(inc('1.2.3-a.1', 'prerelease', 'a'), '1.2.3-a.2')
}

export const fileKept = () => kept('classes/semver.js')
