import assert from 'node:assert/strict'
import { mkdirSync, mkdtempSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'

const { Command, applyConfig, readConfig } = await import('/work/repo/index.js')

function write (files) {
  const folder = mkdtempSync('/work/out/config-')
  for (const [name, content] of Object.entries(files)) {
    mkdirSync(dirname(join(folder, name)), { recursive: true })
    writeFileSync(join(folder, name), typeof content === 'string' ? content : JSON.stringify(content))
  }
  return folder
}

export function defaultOfAnOption () {
  const program = new Command()
  program.option('--port <number>', 'the port', '80')
  program.parse([], { from: 'user' })
  applyConfig(program, { port: '90' })
  assert.equal(program.opts().port, '90')
}

export function keyThatChangesEveryObject () {
  const folder = write({ 'base.json': { port: '80' } })
  writeFileSync(join(folder, 'app.json'), `{ "extends": ${JSON.stringify(join(folder, 'base.json'))}, "__proto__": { "polluted": true } }`)
  try {
    readConfig(join(folder, 'app.json'))
    assert.equal({}.polluted, undefined)
  } finally {
    delete Object.prototype.polluted
  }
}

export function variableThatIsNotSet () {
  const folder = write({ 'app.json': { host: 'https://${SHOP_HOST}/' } })
  assert.throws(() => readConfig(join(folder, 'app.json'), {}), /SHOP_HOST/)
}

export function groupOfASubcommand () {
  const program = new Command()
  const serve = program.command('serve').option('--port <number>')
  program.command('list').option('--serve')
  applyConfig(program, { serve: { port: '90' } })
  assert.equal(serve.opts().port, '90')
}

export function baseIsNotChanged () {
  const folder = write({ 'base.json': { serve: { port: '80' } } })
  const base = join(folder, 'base.json')
  writeFileSync(join(folder, 'app.json'), JSON.stringify({ extends: base, serve: { port: '90' } }))
  assert.equal(readConfig(join(folder, 'app.json')).serve.port, '90')
  assert.equal(readConfig(base).serve.port, '80')
}

export function parserOfAnOption () {
  const program = new Command()
  program.option('--port <n>', 'the port', (text) => Number(text), 80)
  program.option('--tag <names...>', 'names', (text, before = []) => [...before, text.toUpperCase()])
  program.parse([], { from: 'user' })
  applyConfig(program, { port: '90', tag: ['a', 'b'] })
  assert.deepEqual(program.opts(), { port: 90, tag: ['A', 'B'] })
}

export function listWithOneValue () {
  const program = new Command()
  program.option('--file <names...>').addOption(program.createOption('--size <sizes...>').choices(['small', 'large']))
  program.parse([], { from: 'user' })
  applyConfig(program, { file: 'a.txt', size: 'small' })
  assert.deepEqual(program.opts(), { file: ['a.txt'], size: ['small'] })
}

export function pairOfOptions () {
  for (const flags of [['--color <when>', '--no-color'], ['--no-color', '--color <when>']]) {
    for (const value of [false, 'always']) {
      const program = new Command()
      for (const one of flags) program.option(one)
      program.parse([], { from: 'user' })
      applyConfig(program, { color: value })
      assert.equal(program.opts().color, value)
    }
  }
}

export function valueFromTheProgram () {
  const program = new Command()
  program.option('--port <n>').option('--host <name>')
  program.parse([], { from: 'user' })
  program.setOptionValue('port', '1')
  applyConfig(program, { port: '2', host: 'shop' })
  assert.deepEqual(program.opts(), { port: '1', host: 'shop' })
}

export function keyInASingleFile () {
  const folder = write({ 'app.json': '{ "port": "80", "__proto__": { "polluted": true } }' })
  const config = readConfig(join(folder, 'app.json'))
  assert.equal(config.port, '80')
  assert.equal(Object.getPrototypeOf(config), Object.prototype)
  assert.equal({}.polluted, undefined)
}
