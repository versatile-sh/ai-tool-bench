import assert from 'node:assert/strict'
import { kept, REPO } from '/inputs/lib/code.mjs'

const { Command } = await import(`${REPO}/index.js`)

function run (...args) {
  const ran = []
  const program = new Command('mycli').exitOverride().configureOutput({ writeErr () {}, writeOut () {} })
  program.command('build').alias('b2').argument('[file]').option('-v').action((file, options) => ran.push('build', file, options.v))
  program.command('deploy').action(() => ran.push('deploy'))
  program.command('listAll').alias('lA').action(() => ran.push('listAll'))
  program.parse(args, { from: 'user' })
  return ran
}

export function findsTheCommand () {
  assert.deepEqual(run('Build', 'App.js'), ['build', 'App.js', undefined])
  assert.deepEqual(run('BUILD'), ['build', undefined, undefined])
  assert.deepEqual(run('B2'), ['build', undefined, undefined])
  assert.deepEqual(run('dePloy'), ['deploy'])
  for (const word of ['listall', 'LISTALL', 'la', 'LA']) assert.deepEqual(run(word), ['listAll'], word)
}

export function nothingElseBroke () {
  assert.deepEqual(run('build', 'x', '-v'), ['build', 'x', true])
  assert.deepEqual(run('b2', 'x'), ['build', 'x', undefined])
  assert.deepEqual([...run('listAll'), ...run('lA')], ['listAll', 'listAll'])
  assert.throws(() => run('biuld'), { code: 'commander.unknownCommand' })
  assert.throws(() => run('build', '-V'), { code: 'commander.unknownOption' })
}

export const fileKept = () => kept('lib/command.js')
