import assert from 'node:assert/strict'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { Command } = await import(`${REPO}/index.js`)

function source (args, prepare = () => {}, key = 'common') {
  const top = new Command().enablePositionalOptions().option('-c, --common <value>')
  prepare(top)
  const sub = top.command('sub').option('-c, --common <value>').option('--own <value>').action(() => {})
  top.parse(args, { from: 'user' })
  return sub.getOptionValueSourceWithGlobals(key)
}

export const unknownSourceOfTheParent = () => {
  assert.equal(source(['sub', '--common', 'x'], (p) => p.setOptionValueWithSource('common', 'p')), undefined)
}
export const ownTests = () => suite('tests', ['--test', 'tests/*.test.js'])
export const parentNeverSetIt = () => assert.equal(source(['sub', '--common', 'x']), 'cli')
export const knownSourceOfTheParent = () => {
  assert.equal(source(['sub', '--common', 'x'], (p) => p.setOptionValueWithSource('common', 'p', 'config')), 'config')
}
export const optionOfTheCommandOnly = () => {
  assert.equal(source(['sub', '--own', 'x'], (p) => p.setOptionValueWithSource('common', 'p'), 'own'), 'cli')
}
