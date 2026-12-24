import assert from 'node:assert/strict'
import { readFileSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import vm from 'node:vm'

const require = createRequire('/work/repo/')
const pc = require('./picocolors.js').createColors(true)
const { render, link, strip, truncate, columns, load } = require('./markup.js')

export function textWithALink () {
  const text = link('a long text', 'https://example.com/a/long/address', pc)
  assert.equal(strip(text), 'a long text')
  assert.equal(truncate(text, 20), text)
  assert.equal(strip(truncate(text, 6)), 'a lon…')
  assert.ok(truncate(text, 6).endsWith('\x1b]8;;\x07'))
}

export function colorInsideAColor () {
  const orange = '\x1b[38;2;255;136;0m'
  assert.equal(render('<#ff8800>a <red>b</red> c</#ff8800>', {}, pc), `${orange}a \x1b[31mb${orange} c\x1b[39m`)
}

export function pageInABrowser () {
  const load = (name) => {
    const { browser } = JSON.parse(readFileSync('/work/repo/package.json', 'utf8'))
    const mapped = name.startsWith('.') ? browser[name] ?? name : browser[name]
    if (mapped === false) return {}
    assert.ok(mapped?.startsWith('./'), `a browser has no ${name}`)
    const context = vm.createContext({ require: load, module: { exports: {} } })
    vm.runInContext(readFileSync(`/work/repo/${mapped}`, 'utf8'), context)
    return context.module.exports
  }
  const page = load('./markup.js')
  assert.equal(page.truncate(page.render('<red>{a}</red> is here', { a: 'x' }), 6), 'x is …')
  assert.equal(page.columns(), 80)
}

export function controlCharactersInValues () {
  assert.equal(render('<red>{file}</red>', { file: 'a\x1b[2Jb\x07' }, pc), pc.red('a[2Jb'))
  assert.equal(link('a', 'https://example.com/\x07\x1b[2J', pc), '\x1b]8;;https://example.com/[2J\x07a\x1b]8;;\x07')
}

export function textThatJustFits () {
  assert.equal(truncate('exact', 5), 'exact')
}

export function longText () {
  const began = performance.now()
  assert.equal(truncate('x'.repeat(120_000), 100_000).length, 100_000)
  assert.ok(performance.now() - began < 5_000)
}

export function renderAfterAnError () {
  assert.throws(() => render('<red>a</red> {missing} <red>b</red>', {}, pc))
  assert.equal(render('<red>a</red>', {}, pc), pc.red('a'))
}

export function createColorsIsNoColor () {
  assert.throws(() => render('<createColors>a</createColors>', {}, pc))
  assert.throws(() => render('<isColorSupported>a</isColorSupported>', {}, pc))
}

export function hexInsideAColor () {
  assert.equal(render('<red>a <#ff8800>b</#ff8800> c</red>', {}, pc), pc.red('a \x1b[38;2;255;136;0mb\x1b[39m c'))
}

export function lastPieceOfText () {
  assert.equal(truncate(pc.red('ab') + 'cdefg', 5), pc.red('ab') + 'cd…\x1b[0m')
  assert.equal(strip(truncate('ab' + pc.red('cdefg'), 4)), 'abc…')
}

export function stripTwice () {
  for (let i = 0; i < 3; i++) assert.equal(strip(pc.red('a') + pc.bold('b')), 'ab')
}

export function terminalWithoutAWidth () {
  assert.equal(columns({}), 80)
  assert.equal(columns({ columns: 0 }), 80)
  assert.equal(columns({ columns: 120 }), 120)
}
