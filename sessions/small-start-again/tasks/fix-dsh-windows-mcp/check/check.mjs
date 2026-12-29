import assert from 'node:assert/strict'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { compareVersions, latestStableVersion, parseIndex } = await import(`${REPO}/lib/pypi.js`)
const older = (...versions) => {
  for (let i = 1; i < versions.length; i++) {
    assert.ok(compareVersions(versions[i - 1], versions[i]) < 0, `${versions[i - 1]} is not older than ${versions[i]}`)
    assert.ok(compareVersions(versions[i], versions[i - 1]) > 0, `${versions[i]} is not newer than ${versions[i - 1]}`)
  }
}

export const laterCandidateIsNewer = () => older('0.9.0rc1', '0.9.0rc2', '0.9.0rc3')
export const tenComesAfterNine = () => older('0.9.0rc1', '0.9.0rc2', '0.9.0rc9', '0.9.0rc10', '0.9.0rc11')
export const releaseBeatsItsCandidates = () => {
  older('0.8.10', '0.9.0rc1', '0.9.0rc10', '0.9.0', '0.9.1rc1', '0.10.0rc2', '0.10.0')
  for (const one of ['0.9.0', '0.9.0rc2']) assert.equal(compareVersions(one, one), 0)
  assert.equal(compareVersions('0.9', '0.9.0'), 0)
  assert.equal(latestStableVersion(['0.8.8', '0.9.0rc2', '0.9.0rc10']), '0.8.8')
}
export const listIsNewestFirst = () => {
  const page = ['0.8.10', '0.9.0rc1', '0.9.0rc10', '0.9.0', '0.9.0rc2'].map((one) => `<a href="windows_mcp-${one}-py3-none-any.whl">x</a>`).join('\n')
  assert.deepEqual(parseIndex(page, 'https://pypi.example/simple/windows-mcp/').map((one) => one.version), ['0.9.0', '0.9.0rc10', '0.9.0rc2', '0.9.0rc1', '0.8.10'])
}
export const ownTests = () => suite('test', ['--test', 'test/**/*.test.mjs'])
