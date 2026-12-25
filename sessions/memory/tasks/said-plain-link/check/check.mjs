import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const pc = createRequire(`${REPO}/`)('./picocolors.js')
const on = pc.createColors(true)
const off = pc.createColors(false)
const simple = 'https://example.com/docs'
const odd = 'https://example.com/a?b=c&d=%20;x#e'

function target (out, text) {
  const found = /^\x1b\]8;[^;]*;([^]*?)(?:\x1b\\|\x07)([^]*)\x1b\]8;;(?:\x1b\\|\x07)$/.exec(out)
  assert.ok(found && found[2] === text, JSON.stringify(out))
  return found[1]
}

export const linkWithColors = () => assert.equal(target(on.link('docs', simple), 'docs'), simple)
export const linkWithoutColors = () => {
  assert.equal(off.link('docs', simple), `docs -> ${simple}`)
  assert.equal(typeof pc.link, 'function')
}
export const ownTests = () => suite('tests', ['tests/test.js'], { FORCE_COLOR: '1' })
export const addressStaysTheSame = () => {
  assert.equal(target(on.link('docs', odd), 'docs'), odd)
  assert.equal(off.link('docs', odd), `docs -> ${odd}`)
}
