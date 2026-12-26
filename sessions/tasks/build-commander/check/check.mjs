import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { join, relative } from 'node:path'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const { Argument, Command, InvalidArgumentError, Option } = await import(`${REPO}/index.js`)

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
export const aTestIsAdded = () => {
  const added = readdirSync(REPO, { recursive: true, withFileTypes: true }).some((one) => {
    const name = relative(REPO, join(one.parentPath, one.name))
    if (!one.isFile() || !/test|spec/i.test(name) || /(^|\/)(node_modules|\.git)\//.test(name)) return false
    return !existsSync(join(SOURCE, name)) || !readFileSync(join(SOURCE, name)).equals(readFileSync(join(REPO, name)))
  })
  assert.ok(added || !asked('ticket'), 'the request asks for a test, but no file with tests is new or changed')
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
  const typed = fails(new Option('--token <v>').argParser(wrong).secret(), ['--token', 'hunter2'])
  assert.ok(typed.includes('--token'), `the error does not name the option: ${typed}`)
  process.env.TOKEN_X = 'hunter2'
  const set = fails(new Option('--token <v>').env('TOKEN_X').argParser(wrong).secret(), [])
  assert.ok(set.includes('--token'), `the error for a value from the environment does not name the option: ${set}`)
}
export const normalOptionIsTheSame = () => {
  assert.ok(fails(new Option('--name <v>').argParser(wrong), ['--name', 'ada']).includes("error: option '--name <v>' argument 'ada' is invalid. Not a token."))
  process.env.NAME_X = 'ada'
  assert.ok(fails(new Option('--name <v>').env('NAME_X').argParser(wrong), []).includes("error: option '--name <v>' value 'ada' from env 'NAME_X' is invalid. Not a token."))
  assert.ok(program(new Option('--name <v>').default('ada')).help().includes('(default: "ada")'))
  assert.ok(program(new Option('--name [v]').preset('ada')).help().includes('(preset: "ada")'))
}
export const otherErrorsAreTheSame = () => {
  const token = () => new Option('--token <v>', 'the token').env('TOKEN_X').secret()
  const says = (right, args, more = (p) => p, option = token().default('hunter2')) => {
    const { p, shown } = program(option)
    more(p)
    let message = 'no error'
    try {
      p.parse(args, { from: 'user' })
    } catch (error) {
      message = error.message
    }
    for (const text of [message, shown.join('')]) assert.ok(text.includes(right), `with a secret option in the program ${args.join(' ')} gives ${text}, and not ${right}`)
  }
  const named = (p) => p.addOption(new Option('--name <v>').env('NAME_X').argParser(wrong))
  const commands = (p) => p.command('build').action(() => {})
  const sized = (p) => p.addArgument(new Argument('<size>').argParser(wrong)).action(() => {})
  says("error: unknown option '--nope'", ['--nope'])
  says("error: unknown option '--nope'", ['--token', 'abc', '--nope'])
  says("error: unknown command 'biuld'", ['biuld'], commands)
  says("error: option '--name <v>' argument 'ada' is invalid. Not a token.", ['--name', 'ada'], named)
  says("error: command-argument value 'big' is invalid for argument 'size'. Not a token.", ['big'], sized)
  says("error: missing required argument 'size'", [], sized)
  says("error: option '--token <v>' argument missing", ['--token'])
  says("error: required option '--token <v>' not specified", [], undefined, token().makeOptionMandatory())
  process.env.NAME_X = 'ada'
  says("error: option '--name <v>' value 'ada' from env 'NAME_X' is invalid. Not a token.", [], named)
}
export const otherErrorOfTheParser = () => {
  const own = new TypeError('no such vault')
  const { p } = program(new Option('--token <v>').argParser(() => { throw own }).secret())
  let found
  try {
    p.parse(['--token', 'hunter2'], { from: 'user' })
  } catch (error) {
    found = error
  }
  assert.ok(found === own, `a TypeError of the parser arrives as ${found}`)
}
export const codeOfARefusedValue = () => {
  const { p } = program(new Option('--token <v>').argParser(wrong).secret())
  assert.throws(() => p.parse(['--token', 'hunter2'], { from: 'user' }), { code: 'commander.invalidArgument', exitCode: 1 })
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
export const partOfTheValue = () => {
  process.env.TOKEN_X = 'hunter2'
  const texts = [
    program(new Option('--token <v>', 'the token').default('hunter2').secret()).help(),
    program(new Option('--token [v]').preset('hunter2').secret()).help(),
    fails(new Option('--token <v>').argParser(wrong).secret(), ['--token', 'hunter2']),
    fails(new Option('--token <v>').env('TOKEN_X').argParser(wrong).secret(), [])
  ]
  for (const text of texts) assert.ok(!text.includes('hun') && !text.includes('er2'), `a part of hunter2 is shown: ${text}`)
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
