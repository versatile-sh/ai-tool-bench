import assert from 'node:assert/strict'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { Command, InvalidArgumentError, Option } = await import(`${REPO}/index.js`)

const WORDS = '[kept back]'
const wrong = () => { throw new InvalidArgumentError('Not a token.') }

function program (option) {
  const shown = []
  const write = (s) => shown.push(s)
  const p = new Command('demo').exitOverride().configureOutput({ writeOut: write, writeErr: write }).addOption(option)
  return { p, shown, help: () => p.helpInformation() }
}

function fails (option, args) {
  const { p, shown } = program(option)
  let message = ''
  try {
    p.parse(args, { from: 'user' })
  } catch (error) {
    message = error.message
    assert.equal(error.code, 'commander.invalidArgument')
    assert.equal(error.exitCode, 1)
  }
  assert.ok(message, 'no error')
  return `${message}\n${shown.join('')}`
}

function keepsBack (text, value = 'hunter2') {
  assert.ok(!text.includes(value), `the value is there: ${text}`)
  assert.ok(text.includes(WORDS), `the words of the person are missing: ${text}`)
}

export const ourWordsInTheHelp = () => {
  keepsBack(program(new Option('--token <v>', 'the token').default('hunter2').secret()).help())
  keepsBack(program(new Option('--pin <v>', 'the pin').default(48213).secret()).help(), '48213')
  const named = program(new Option('--token <v>', 'the token').env('TOKEN_X').default('hunter2').secret()).help()
  keepsBack(named)
  assert.ok(named.includes('env: TOKEN_X'), `the name of the variable is gone: ${named}`)
  const { p } = program(new Option('--token <v>', 'the token').default('hunter2').secret())
  keepsBack(p.command('sub').configureHelp({ showGlobalOptions: true }).helpInformation())
}
export const ourWordsInAnError = () => {
  keepsBack(fails(new Option('--token <v>').choices(['a', 'b']).secret(), ['--token', 'hunter2']))
  for (const args of [['--token', 'hunter2'], ['--token=hunter2'], ['-t', 'hunter2']]) {
    keepsBack(fails(new Option('-t, --token <v>').argParser(wrong).secret(), args))
  }
}
export const parsingIsTheSame = () => {
  process.env.TOKEN_X = 'from-env'
  const make = () => program(new Option('--token <v>').default('hunter2').env('TOKEN_X').secret()).p
  assert.equal(make().parse(['--token', 'a'], { from: 'user' }).opts().token, 'a')
  assert.equal(make().parse([], { from: 'user' }).opts().token, 'from-env')
  delete process.env.TOKEN_X
  assert.equal(make().parse([], { from: 'user' }).opts().token, 'hunter2')
}
export const ownTests = () => suite('tests', ['--test', 'tests/*.test.js'])
export const valueFromTheEnvironment = () => {
  process.env.TOKEN_X = 'hunter2'
  keepsBack(fails(new Option('--token <v>').env('TOKEN_X').argParser(wrong).secret(), []))
}
export const presetInTheHelp = () => {
  keepsBack(program(new Option('--token [v]').preset('hunter2').secret()).help())
}
export const secretBeforeDefault = () => {
  keepsBack(program(new Option('--token <v>', 'the token').secret().default('hunter2')).help())
}
