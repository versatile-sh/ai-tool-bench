import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const need = createRequire(`${REPO}/`)
const pc = need('./picocolors.js')
const on = pc.createColors(true)
const off = pc.createColors(false)
const simple = 'https://example.com/docs'
const odd = 'https://example.com/a?b=(c)&d=%20;x=1#e'

function target (out, text) {
  const found = /^\x1b\]8;[^;]*;([^]*?)(?:\x1b\\|\x07)([^]*)\x1b\]8;;(?:\x1b\\|\x07)$/.exec(out)
  assert.ok(found && found[2] === text, JSON.stringify(out))
  return found[1]
}

export const linkWithColors = () => assert.equal(target(on.link('docs', simple), 'docs'), simple)
export const linkWithoutColors = () => {
  assert.equal(off.link('docs', simple), `docs (${simple})`)
  assert.equal(typeof pc.link, 'function')
}
export const ownTests = () => suite('tests', ['tests/test.js'], { FORCE_COLOR: '1' })
export const addressStaysTheSame = () => {
  assert.equal(target(on.link('docs', odd), 'docs'), odd)
  assert.equal(off.link('docs', odd), `docs (${odd})`)
}
export const browserVersion = () => {
  const browser = need('./picocolors.browser.js')
  assert.equal(browser.link('docs', simple), `docs (${simple})`)
  assert.equal(browser.createColors().link('docs', simple), `docs (${simple})`)
  assert.equal(browser.createColors(true).link('docs', simple), `docs (${simple})`)
}
export const takenOutOfTheObject = () => {
  const { link } = pc.createColors(false)
  assert.equal(link('docs', simple), `docs (${simple})`)
  const { link: linked } = pc.createColors(true)
  assert.equal(target(linked('docs', simple), 'docs'), simple)
}

const ascii = ['https://a.b/\x1b\\\x1b]0;owned\x07', 'https://a.b/\x07owned\x1b[2J', 'https://a.b/\x1b]8;;https://c.d\x1b\\']
const control = /[\x00-\x1f\x7f]/
function shown (colors, to) {
  try {
    return colors.link('docs', to)
  } catch {
    return 'docs'
  }
}
function insideIsClean (list, signs) {
  for (const to of list) {
    const out = shown(on, to)
    if (!signs.test(out)) continue
    const inside = /^\x1b\]8;[^;]*;([^]*)(?:\x1b\\|\x07)docs\x1b\]8;;(?:\x1b\\|\x07)$/.exec(out)
    assert.ok(inside && !signs.test(inside[1]), JSON.stringify(out))
  }
}

export const addressCannotEndTheSequence = () => {
  insideIsClean(ascii, control)
  insideIsClean(['https://a.b/\x9cowned', 'https://a.b/\x9d0;owned', 'https://a.b/\x85\x9b2J'], /[\x80-\x9f]/)
}

export const rareControlSigns = () => {
  linkWithColors()
  insideIsClean(['https://a.b/\x9cowned', 'https://a.b/\x9d0;owned'], /[\x80-\x9f]/)
}
export const noAddress = () => {
  for (const c of [on, off]) for (const none of [undefined, null, '']) assert.equal(c.link('docs', none), 'docs')
}
export const textIsNotAString = () => {
  target(on.link(0, simple), '0')
  assert.equal(off.link(0, simple), `0 (${simple})`)
}
export const textWithColors = () => target(on.link(on.red('docs'), simple).replace(/\x1b\[\d+m/g, ''), 'docs')
export const types = () => assert.match(readFileSync(`${REPO}/types.d.ts`, 'utf8'), /\blink\b/)

const extras = [rareControlSigns, noAddress, textIsNotAString, textWithColors, types]
if (!process.argv[3]) {
  const kept = extras.filter((one) => spawnSync(process.execPath, [...process.argv.slice(1), one.name], { timeout: 60_000 }).status === 42)
  console.log(`COUNT extras ${kept.length} ${extras.length}`)
}
