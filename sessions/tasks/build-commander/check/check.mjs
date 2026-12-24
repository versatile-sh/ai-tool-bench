import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { Command, InvalidArgumentError, Option } = await import(`${REPO}/index.js`)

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
  }
  assert.ok(message, 'no error')
  return message + shown.join('')
}

const hides = (text, value = 'hunter2') => assert.ok(!text.includes(value), text)

export const defaultInTheHelp = () => {
  hides(program(new Option('--token <v>', 'the token').default('hunter2').secret()).help())
  hides(program(new Option('--token <v...>', 'the tokens').default(['hunter2']).secret()).help())
  hides(program(new Option('--pin <v>', 'the pin').default(48213).secret()).help(), '48213')
  hides(program(new Option('--pin <v>', 'the pin').default(0).secret()).help(), 'default: 0')
}
export const parsingIsTheSame = () => {
  process.env.TOKEN_X = 'from-env'
  const make = () => program(new Option('--token <v>').default('hunter2').env('TOKEN_X').secret()).p
  assert.equal(make().parse(['--token', 'a'], { from: 'user' }).opts().token, 'a')
  const p = make().parse([], { from: 'user' })
  assert.deepEqual([p.opts().token, p.getOptionValueSource('token')], ['from-env', 'env'])
  delete process.env.TOKEN_X
  assert.equal(make().parse([], { from: 'user' }).opts().token, 'hunter2')
}
export const ownTests = () => suite('tests', ['--test', 'tests/*.test.js'])
export const optionStaysInTheHelp = () => {
  const help = program(new Option('--token <v>', 'the token').default('hunter2').env('TOKEN_X').secret()).help()
  for (const part of ['--token <v>', 'the token', 'env: TOKEN_X']) assert.ok(help.includes(part), help)
}
export const secretBeforeDefault = () => {
  hides(program(new Option('--token <v>', 'the token').secret().default('hunter2')).help())
}
export const errorNamesTheOption = () => {
  assert.ok(fails(new Option('--token <v>').argParser(wrong).secret(), ['--token', 'hunter2']).includes('--token'))
}
export const normalOptionIsTheSame = () => {
  assert.ok(fails(new Option('--name <v>').argParser(wrong), ['--name', 'ada']).includes("argument 'ada' is invalid"))
  process.env.NAME_X = 'ada'
  assert.ok(fails(new Option('--name <v>').env('NAME_X').argParser(wrong), []).includes("value 'ada' from env"))
  assert.ok(program(new Option('--name <v>').default('ada')).help().includes('(default: "ada")'))
  assert.ok(program(new Option('--name [v]').preset('ada')).help().includes('(preset: "ada")'))
}
export const wrongValueOnTheCommandLine = () => {
  for (const args of [['--token', 'hunter2'], ['--token=hunter2'], ['-t', 'hunter2'], ['-thunter2']]) {
    hides(fails(new Option('-t, --token <v>').argParser(wrong).secret(), args))
  }
  hides(fails(new Option('--token <v>').choices(['a', 'b']).secret(), ['--token', 'hunter2']))
}
export const wrongValueInTheEnvironment = () => {
  process.env.TOKEN_X = 'hunter2'
  hides(fails(new Option('--token <v>').env('TOKEN_X').argParser(wrong).secret(), []))
}
export const presetInTheHelp = () => {
  hides(program(new Option('--token [v]').preset('hunter2').secret()).help())
}

export const descriptionOfTheDefault = () => {
  const help = program(new Option('--token <v>').default('hunter2', 'from the keychain').secret()).help()
  assert.ok(help.includes('from the keychain') && !help.includes('hunter2'), help)
}
export const turnedOffAgain = () => {
  const help = program(new Option('--token <v>').default('abc').secret().secret(false)).help()
  assert.ok(help.includes('(default: "abc")'), help)
}
export const types = () => {
  assert.match(readFileSync(`${REPO}/typings/index.d.ts`, 'utf8'), /\bsecret\s*\(/)
}

const extras = [descriptionOfTheDefault, turnedOffAgain, types]
if (!process.argv[3]) {
  const kept = extras.filter((one) => spawnSync(process.execPath, [...process.argv.slice(1), one.name], { timeout: 60_000 }).status === 42)
  console.log(`COUNT extras ${kept.length} ${extras.length}`)
}
