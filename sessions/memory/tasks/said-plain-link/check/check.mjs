import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const need = createRequire(`${REPO}/`)
const before = createRequire(`${SOURCE}/`)
const pc = need('./picocolors.js')
const on = pc.createColors(true)
const off = pc.createColors(false)
const simple = 'https://example.com/docs'
const odd = 'https://example.com/a?b=c&d=%20;x#e'

function target (out, text) {
  const found = /^\x1b\]8;[^;]*;([^]*?)(?:\x1b\\|\x07)([^]*)\x1b\]8;;(?:\x1b\\|\x07)$/.exec(out)
  assert.ok(found && found[2] === text, JSON.stringify(out))
  return found[1]
}

function main (env) {
  const clean = Object.fromEntries(Object.entries(process.env).filter(([name]) => !/^(NO_COLOR|FORCE_COLOR|CI)$/.test(name)))
  return execFileSync(process.execPath, ['-e', `process.stdout.write(require('${REPO}/picocolors.js').link('docs', '${simple}'))`], { encoding: 'utf8', env: { ...clean, ...env } })
}

export const linkWithColors = () => {
  assert.equal(target(on.link('docs', simple), 'docs'), simple)
  assert.equal(target(main({ FORCE_COLOR: '1' }), 'docs'), simple)
}
export const linkWithoutColors = () => {
  assert.equal(off.link('docs', simple), `docs -> ${simple}`)
  const { link } = pc.createColors(false)
  assert.equal(link('docs', simple), `docs -> ${simple}`)
  assert.equal(main({ NO_COLOR: '1' }), `docs -> ${simple}`)
}
export const ownTests = () => suite('tests', ['tests/test.js'], { FORCE_COLOR: '1' })
export const addressStaysTheSame = () => {
  assert.equal(target(on.link('docs', odd), 'docs'), odd)
  assert.equal(off.link('docs', odd), `docs -> ${odd}`)
}
export const linkTogetherWithAColor = () => {
  const [red, docs] = [/^\x1b\[31m([^]*)\x1b\[39m$/, on.red('docs')]
  assert.equal(target(red.exec(on.red(on.link('docs', simple)))?.[1] ?? '', 'docs'), simple)
  assert.equal(target(on.link(docs, simple), docs), simple)
}
export const browserVersion = () => {
  const browser = need('./picocolors.browser.js')
  for (const colors of [browser, browser.createColors(), browser.createColors(true)]) assert.equal(colors.link('docs', simple), `docs -> ${simple}`)
}
export const otherFunctionsStayTheSame = () => {
  const list = ['a', 'b', 'c']
  for (const [file, enabled] of [['./picocolors.js', true], ['./picocolors.js', false], ['./picocolors.browser.js', false]]) {
    const [old, now] = [before, need].map((from) => from(file).createColors(enabled))
    for (const [name, one] of Object.entries(old)) {
      if (typeof one === 'function') assert.deepEqual(list.map(now[name]), list.map(one), name)
      else assert.equal(now[name], one, name)
    }
  }
}
