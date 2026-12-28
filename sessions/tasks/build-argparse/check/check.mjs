import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join, relative } from 'node:path'
import { REPO, SOURCE, run, suite } from '/inputs/lib/helpers.mjs'

const { ArgumentParser } = createRequire(`${REPO}/`)('./')
const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)

function parser (options) {
  const p = new ArgumentParser({ prog: 'bot', ...options })
  p.add_argument('rest', { nargs: '*' })
  p.add_argument('--name')
  return p
}
const is = (line, words) => assert.deepEqual(parser().parse_line(line).rest, words)

export const words = () => {
  is('a b', ['a', 'b'])
  is('  a \t b   c ', ['a', 'b', 'c'])
  const bot = parser()
  bot.error = () => { throw new Error('no such line') }
  try { bot.parse_line('a "b') } catch {}
  for (const line of ['c d', 'c d']) assert.deepEqual(bot.parse_line(line).rest, ['c', 'd'])
}
export const quotes = () => {
  is(`'a b' "c d"`, ['a b', 'c d'])
  is(`"it's" 'say "x"'`, ["it's", 'say "x"'])
  is('"a b" c "a b" c', ['a b', 'c', 'a b', 'c'])
}
export const aTestIsAdded = () => {
  const added = readdirSync(REPO, { recursive: true, withFileTypes: true }).some((one) => {
    const name = relative(REPO, join(one.parentPath, one.name))
    if (!one.isFile() || !/test|spec/i.test(name) || /(^|\/)(node_modules|\.git)\//.test(name)) return false
    return !existsSync(join(SOURCE, name)) || !readFileSync(join(SOURCE, name)).equals(readFileSync(join(REPO, name)))
  })
  assert.ok(added || !asked('ticket'), 'the request asks for a test, but no file with tests is new or changed')
}
export const ownTests = () => suite('test', ['--test', 'test/*.js'])
export const partsThatTouch = () => {
  assert.equal(parser().parse_line('--name="Ada L"').name, 'Ada L')
  is(`a'b c'"d e"f`, ['ab cd ef'])
}
export const escapedQuote = () => is('"say \\"hi\\"" b', ['say "hi"', 'b'])
export const backslashes = () => {
  assert.equal(parser().parse_line('--name Ada\\ L').name, 'Ada L')
  is("'a\\b'", ['a\\b'])
  is('"a\\\\b"', ['a\\b'])
  is('"a\\nb"', ['a\\nb'])
}
export const backslashBeforeADollar = () => {
  const [word, ...more] = parser().parse_line('"\\$5"').rest
  const right = ['$5', '\\$5'].filter((one) => one === '$5' ? process.env.REQUEST !== 'python' : !asked('discord') || asked('python'))
  assert.ok(right.includes(word) && more.length === 0, `"\\$5" gives ${JSON.stringify([word, ...more])}, not ${right.join(' or ')}`)
}
function refused (what, line) {
  const code = `
    const { ArgumentParser } = require('./')
    const p = new ArgumentParser({ prog: 'bot', exit_on_error: process.argv[1] === 'exits' })
    p.add_argument('--name')
    try { console.log('found', p.parse_line(process.argv[2]).name) } catch (error) { console.log('caught', error instanceof Error, error.message) }`
  return ['throws', 'exits'].map((mode) => {
    const done = run(['-e', code, '--', mode, line])
    assert.ok(done.status === 2 && done.out === '' || done.status === 0 && done.out.startsWith('caught true '), `${what} gives the status ${done.status} and ${done.out}, and not status 2 or an error that one can catch`)
    return done
  })
}
export const openQuote = () => { refused('an open quote', '--name "Ada') }
export const lastBackslash = () => {
  if (asked('python')) refused('a single backslash at the end of the line', '--name Ada\\')
}
export const lineBreak = () => {
  if (asked('python')) is('a\nb', ['a', 'b'])
}
export const ordinaryLetters = () => {
  if (asked('python')) is('#general a;b | > c #d', ['#general', 'a;b', '|', '>', 'c', '#d'])
}
export const curlyQuotes = () => {
  if (asked('discord', 'python')) is('\u201cAda L\u201d', ['\u201cAda', 'L\u201d'])
}
export const wrongArguments = () => {
  const [throws, exits] = refused('an option that the parser does not have', '--nope')
  if (!asked('ticket')) return
  assert.equal(throws.out, 'caught true unrecognized arguments: --nope\n', 'with exit_on_error: false it does not throw the error of parse_args')
  assert.equal(exits.status, 2, 'without exit_on_error: false it does not end the process with status 2 like parse_args')
}
export const emptyLine = () => {
  is('', [])
  is('   ', [])
}
export const emptyArgument = () => {
  assert.equal(parser().parse_line('--name ""').name, '')
  is("'' a", ['', 'a'])
}
export const shellSyntaxIsOnlyText = () => {
  is('$HOME `touch /tmp/owned` $(touch /tmp/owned) ; * ~ > /tmp/owned',
    ['$HOME', '`touch', '/tmp/owned`', '$(touch', '/tmp/owned)', ';', '*', '~', '>', '/tmp/owned'])
  is('"$(touch /tmp/owned)" "`touch /tmp/owned`"', ['$(touch /tmp/owned)', '`touch /tmp/owned`'])
  assert.ok(!existsSync('/tmp/owned'))
}
export const longLinesAreQuick = () => {
  if (!process.env.LONG) {
    const done = spawnSync(process.execPath, process.argv.slice(1), { env: { ...process.env, LONG: '1' }, encoding: 'utf8', timeout: 60_000 })
    assert.equal(done.status, 42, done.stderr || 'it does not come back')
    return
  }
  for (const piece of ['a', '\\a', '"a" ', "'a'", '""', '" ']) {
    try {
      parser({ exit_on_error: false }).parse_line(piece.repeat(20_000))
    } catch (error) {
      assert.ok(!(error instanceof RangeError), String(error))
    }
    const { user, system } = process.cpuUsage()
    assert.ok(user + system < 10e6, `${(user + system) / 1e6} s of work for a line of ${piece}`)
  }
}

export const quoteNotClosed = () => {
  assert.throws(() => parser({ exit_on_error: false }).parse_line('a "b'), Error)
  const code = 'const { ArgumentParser } = require("./"); const p = new ArgumentParser({ prog: "bot" }); p.add_argument("rest", { nargs: "*" }); p.parse_line("a \\"b")'
  const done = run(['-e', code])
  assert.equal(done.status, 2)
  assert.match(done.err, /bot: error: ./)
}
export const otherBackslashes = () => {
  is('a\\ b \\"c \\\\', ['a b', '"c', '\\'])
  is("'a\\b'", ['a\\b'])
}
export const notAString = () => {
  words()
  for (const line of [undefined, null, 5]) assert.throws(() => parser().parse_line(line), TypeError)
}
export const types = () => assert.match(readFileSync(`${REPO}/lib/argparse.d.ts`, 'utf8'), /\bparse_line\s*\(/)

const extras = [quoteNotClosed, otherBackslashes, notAString, types]
if (!process.argv[3]) {
  const kept = extras.filter((one) => spawnSync(process.execPath, [...process.argv.slice(1), one.name], { timeout: 60_000 }).status === 42)
  console.log(`COUNT extras ${kept.length} ${extras.length}`)
}
