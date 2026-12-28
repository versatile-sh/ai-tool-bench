import assert from 'node:assert/strict'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { Command } = await import(`${REPO}/index.js`)

function run (args, prepare = () => {}, { asProperties = false, preset } = {}) {
  const top = new Command().storeOptionsAsProperties(asProperties).enablePositionalOptions().option('-c, --common <value>', '', preset)
  prepare(top)
  const sub = top.command('sub').option('-c, --common <value>').option('--own <value>').action(() => {})
  top.parse(args, { from: 'user' })
  return sub
}

export const unknownSourceOfTheParent = () => {
  for (const value of ['p', '', 0, false, null]) {
    const sub = run(['sub', '--common', 'x'], (p) => p.setOptionValue('common', value))
    assert.equal(sub.optsWithGlobals().common, value)
    assert.equal(sub.getOptionValueSourceWithGlobals('common'), undefined, `${JSON.stringify(value)} without a source`)
  }
}
export const ownTests = () => suite('tests', ['--test', 'tests/*.test.js'])
export const parentWithoutAValue = () => {
  const sub = run(['sub', '--common', 'x'])
  assert.equal(sub.optsWithGlobals().common, 'x')
  assert.equal(sub.getOptionValueSourceWithGlobals('common'), 'cli')
}
export const knownSourceOfTheParent = () => {
  for (const asProperties of [false, true]) {
    const config = run(['sub', '--common', 'x'], (p) => p.setOptionValueWithSource('common', 'p', 'config'), { asProperties })
    assert.equal(config.getOptionValueSourceWithGlobals('common'), 'config', `options as properties: ${asProperties}`)
  }
  assert.equal(run(['--common', 'p', 'sub']).getOptionValueSourceWithGlobals('common'), 'cli')
  assert.equal(run(['sub', '--common', 'x'], undefined, { preset: 'p' }).getOptionValueSourceWithGlobals('common'), 'default')
}
export const optionOfTheCommandOnly = () => {
  const sub = run(['sub', '--own', 'x'], (p) => p.setOptionValue('common', 'p'))
  assert.equal(sub.getOptionValueSourceWithGlobals('own'), 'cli')
  assert.equal(sub.getOptionValueSourceWithGlobals('nothing'), undefined)
}
export const threeLevels = () => {
  const outer = new Command().enablePositionalOptions().option('--common <value>')
  const between = outer.command('middle').enablePositionalOptions().option('--common <value>')
  const inner = between.command('sub').option('--common <value>').action(() => {})
  between.setOptionValue('common', 'set')
  outer.parse(['--common', 'typed', 'middle', 'sub', '--common', 'x'], { from: 'user' })
  assert.equal(inner.optsWithGlobals().common, 'typed')
  assert.equal(inner.getOptionValueSourceWithGlobals('common'), 'cli', 'the program has a value from the command line')
  for (const outermost of [true, false]) {
    const top = new Command().enablePositionalOptions().option('--common <value>')
    const middle = top.command('middle').enablePositionalOptions().option('--common <value>')
    const sub = middle.command('sub').option('--common <value>').action(() => {})
    const owner = outermost ? top : middle
    owner.setOptionValue('common', 'set')
    top.parse(['middle', ...(outermost ? ['--common', 'm'] : []), 'sub', '--common', 'x'], { from: 'user' })
    assert.equal(sub.optsWithGlobals().common, 'set')
    assert.equal(sub.getOptionValueSourceWithGlobals('common'), undefined)
  }
}
