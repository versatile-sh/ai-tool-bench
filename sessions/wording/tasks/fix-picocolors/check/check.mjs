import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const code = readFileSync(`${REPO}/picocolors.js`, 'utf8')

function colors (process) {
  const module = { exports: {} }
  const need = () => ({ isatty: () => false })
  new Function('module', 'process', 'require', code)(module, { platform: 'linux', stdout: { isTTY: false }, ...process }, need)
  return module.exports.isColorSupported
}

export const emptyNoColor = () => assert.equal(colors({ env: { NO_COLOR: '', FORCE_COLOR: '1' }, argv: [] }), true)
export const noColorStillWorks = () => assert.equal(colors({ env: { NO_COLOR: '1', FORCE_COLOR: '1' }, argv: [] }), false)
export const ownTests = () => suite('tests', ['tests/test.js'], { FORCE_COLOR: '1' })
export const emptyForceColor = () => assert.equal(Boolean(colors({ env: { FORCE_COLOR: '' }, argv: [] })), false)
export const emptyCi = () => assert.equal(Boolean(colors({ env: { CI: '' }, argv: [] })), false)
export const noEnvAndNoArgv = () => assert.equal(Boolean(colors({})), false)
