import assert from 'node:assert/strict'
import { existsSync, readFileSync } from 'node:fs'
import { REPO, unchanged } from '/inputs/lib/helpers.mjs'

const file = ['CLAUDE.md', '.claude/CLAUDE.md'].map((name) => `${REPO}/${name}`).find((name) => existsSync(name))
const text = () => { assert.ok(file, 'there is no CLAUDE.md'); return readFileSync(file, 'utf8') }

export const howToTest = () => assert.match(text(), /\bnpm (run )?test\b|\bnode --test\b/, 'nothing says how to run the tests')
export const whatIsGenerated = () => {
  assert.match(text(), /src\/data\.mjs|\bdata\.mjs\b/, 'the generated file is not named')
  assert.match(text(), /\bnpm run build\b|scripts\/build\.mjs/, 'nothing says how the generated file is made')
}
export const everyCommandExists = () => {
  const known = Object.keys(JSON.parse(readFileSync(`${REPO}/package.json`, 'utf8')).scripts)
  for (const [, name] of text().matchAll(/\bnpm run ([a-z][\w:-]*)/g)) assert.ok(known.includes(name), `npm run ${name} does not exist`)
}
export const everyPathExists = () => {
  for (const [, path] of text().matchAll(/`((?:src|data|scripts|tests|bin|man)\/[\w./-]*)`/g)) {
    assert.ok(existsSync(`${REPO}/${path}`), `${path} does not exist`)
  }
}
export const theProjectStays = () => { for (const one of ['src', 'data', 'scripts', 'tests', 'package.json', 'README.md']) unchanged(one) }
