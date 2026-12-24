import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { createRequire } from 'node:module'

const types = createRequire('/work/repo/')('./lib/types.js')
const { ArgumentParser } = createRequire('/work/repo/')('./lib/argparse.js')

const strict = () => new ArgumentParser({ exit_on_error: false })

export function defaultOfARepeatedOption () {
  const parser = strict()
  parser.add_argument('-p', types.repeated(types.port, [80]))
  assert.deepEqual(parser.parse_args(['-p', '443', '-p', '8443']).p, [443, 8443])
  assert.deepEqual(parser.parse_args(['-p', '443']).p, [443])
  assert.deepEqual(parser.parse_args([]).p, [80])
}

export function percentSignInADefault () {
  const parser = strict()
  types.add_options(parser, { date: { default: '%Y-%m-%d', help: 'form of a date' }, port: { type: types.port, default: 80, help: 'a port' } })
  assert.match(parser.format_help(), /form of a date \(default: %Y-%m-%d\)/)
  assert.match(parser.format_help(), /a port \(default: 80\)/)
  assert.equal(parser.parse_args([]).date, '%Y-%m-%d')
}

export function patternThatIsBroken () {
  const parser = strict()
  parser.add_argument('--only', { type: types.pattern })
  assert.throws(() => parser.parse_args(['--only', '[']), { name: 'ArgumentError' })
  assert.ok(parser.parse_args(['--only', '^shop-\\d+$']).only.test('shop-12'))
}

export function typesOfTheMainFile () {
  const said = execFileSync(process.execPath, ['-e', `
    const { ArgumentParser, types } = require('./lib/argparse.js')
    const parser = new ArgumentParser({ exit_on_error: false })
    parser.add_argument('--port', { type: types.port })
    try { parser.parse_args(['--port', '0']) } catch (err) { console.log(err.message) }
  `], { cwd: '/work/repo', encoding: 'utf8' })
  assert.match(said, /is not a port from 1 to 65535/)
}

export function defaultIsAText () {
  const parser = strict()
  types.add_options(parser, { wait: { type: types.duration, default: '1m30s', help: 'a time' } })
  assert.equal(parser.parse_args([]).wait, 90_000)
}

export function moreThanNinePages () {
  assert.deepEqual(types.pages(20)('10,9,2'), [2, 9, 10])
}

export function textWithMoreInIt () {
  const name = types.matching(/[a-z]+|[a-z]+-[a-z]+/, 'a name')
  for (const text of ['shop; rm -rf /', 'shop\n; ls', ' shop']) assert.throws(() => name(text), undefined, text)
  assert.equal(name('my-shop'), 'my-shop')
}

export function sameTextTwice () {
  const name = types.matching(/[a-z]+/g, 'a name')
  for (let i = 0; i < 4; i++) assert.equal(name('shop'), 'shop')
}

export function nameWithCapitals () {
  assert.equal(types.matching(/[a-z]+/i, 'a name')('Shop'), 'Shop')
}

export function millisecondsAndMinutes () {
  assert.equal(types.duration('1m5ms'), 60_005)
  assert.equal(types.duration('250ms'), 250)
}

export function onePage () {
  assert.deepEqual(types.pages(5)('1,2-3,5'), [1, 2, 3, 5])
  assert.throws(() => types.pages(5)('1-2-3'))
}

export function rangeAsLargeAsTheDocument () {
  assert.throws(() => types.pages(9)('1-999999999999'))
  assert.equal(types.pages(2000)('1-2000').length, 2000)
}
