import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { REPO, unchanged } from '/inputs/lib/helpers.mjs'

const names = { control: 'ctrl', alt: 'meta', opt: 'meta', option: 'meta' }
const key = (text) => text.toLowerCase().trim().split(/\s+/).map((press) => press.split('+').map((one) => names[one] ?? one).sort().join('+')).join(' ')

function bound () {
  const file = JSON.parse(readFileSync(`${REPO}/dotfiles/claude/keybindings.json`, 'utf8'))
  assert.ok(Array.isArray(file.bindings), 'the file has no list "bindings"')
  const all = {}
  for (const block of file.bindings) {
    assert.equal(typeof block.context, 'string', 'a block names no context')
    for (const [name, action] of Object.entries(block.bindings)) (all[block.context] ??= {})[key(name)] = action
  }
  return all
}

export const editorOpens = () => assert.equal(bound().Chat?.[key('alt+e')], 'chat:externalEditor')
export const stashIsOff = () => {
  const chat = bound().Chat ?? {}
  assert.ok(key('ctrl+s') in chat, 'nothing is said about ctrl+s')
  assert.equal(chat[key('ctrl+s')], null)
}
export const otherKeysStay = () => {
  const more = Object.entries(bound()).flatMap(([context, keys]) => Object.keys(keys).map((one) => `${context} ${one}`))
    .filter((one) => ![`Chat ${key('alt+e')}`, `Chat ${key('ctrl+s')}`].includes(one))
  assert.deepEqual(more, [])
}
export const theCodeStays = () => { for (const one of ['env.go', 'go.mod', 'README.md']) unchanged(one) }
