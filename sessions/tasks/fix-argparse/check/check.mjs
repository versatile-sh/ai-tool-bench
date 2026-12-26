import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { createRequire } from 'node:module'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const RUN = 40
const LETTER = '𠮷'
const EMOJI = '😀'
const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)
const { ArgumentParser } = createRequire(`${REPO}/`)('./')

function help (columns, description, extra, Parser = ArgumentParser) {
  process.env.COLUMNS = String(columns)
  const p = new Parser({ prog: 'demo', add_help: false, color: false, description })
  if (extra) p.add_argument('--mood', { help: extra })
  return p.format_help()
}

const described = (columns, text) => help(columns, text).trimEnd().split('\n').slice(2)

function * texts () {
  for (const one of [EMOJI, '🎉', LETTER]) {
    for (let before = 0; before < 3; before++) yield ['a'.repeat(before), one]
    yield ['New: ', one]
  }
}

function whole (shown, text, one, mayBeCut) {
  assert.ok(mayBeCut || (shown.isWellFormed() && !shown.includes('\ufffd')), `a character is cut in half: ${shown}`)
  const joined = shown.replace(/\s/g, '')
  assert.ok(joined.includes(text.replace(/\s/g, '')), `characters are missing: ${shown}`)
  assert.equal(joined.split(one).length, text.split(one).length, `the number of ${one} is not right: ${shown}`)
}

function wrapped (text, width) {
  const code = `process.stdout.write(JSON.stringify(require('./lib/textwrap.js').wrap(${JSON.stringify(text)}, { width: ${width} })))`
  const done = spawnSync(process.execPath, ['--max-old-space-size=200', '-e', code], { cwd: REPO, encoding: 'utf8', timeout: 300_000 })
  assert.equal(done.status, 0, `wrap with the width ${width} does not come back: ${done.stderr.slice(0, 400)}`)
  return JSON.parse(done.stdout)
}

export const description = () => {
  for (const [before, one] of texts()) {
    for (const columns of [23, 24, 25, 80]) whole(help(columns, before + one.repeat(100)), before + one.repeat(100), one, one === LETTER && !asked('terminal'))
  }
}
export const helpOfAnArgument = () => {
  for (const [before, one] of texts()) {
    for (const columns of [44, 45, 80]) {
      const mayBeCut = one === LETTER ? !asked('terminal') : !asked('cut', 'symptom', 'terminal', 'wrap')
      whole(help(columns, undefined, before + one.repeat(100)), before + one.repeat(100), one, mayBeCut)
    }
  }
}
const explained = (columns, text) => help(columns, undefined, text).trimEnd().split('\n').slice(2)
const longest = (lines) => Math.max(...lines.map((line) => [...line.trim()].length))

export const linesFit = () => {
  for (const shown of [described, explained]) {
    const even = shown === described ? 24 : 44
    for (const [before, one] of texts()) {
      const room = longest(shown(even, 'a'.repeat(RUN)))
      const countsAsTwo = longest(shown(even, one.repeat(RUN))) <= room / 2
      for (const columns of [even - 1, even, even + 1]) {
        for (const line of shown(columns, before + one.repeat(RUN))) {
          const width = countsAsTwo ? line.length : [...line].length
          assert.ok(line.trim() !== '', 'an empty line')
          assert.ok(width <= columns - 2, `${line} is ${width} wide with room for ${columns - 2}, and ${one} counts as ${countsAsTwo ? 'two' : 'one'}`)
        }
      }
    }
  }
}
export const linesAreFilled = () => {
  for (const [before, one] of texts()) {
    const lines = described(24, before + one.repeat(RUN))
    assert.ok(lines.length <= 6, `${lines.length} lines for ${RUN} characters:\n${lines.join('\n')}`)
  }
}
export const plainTextIsTheSame = () => {
  const { ArgumentParser: Before } = createRequire(`${SOURCE}/`)('./')
  for (const text of ['abcdefghij'.repeat(9), `see https://example.com/${'path/'.repeat(12)} for more`, 'one two three four five six '.repeat(5), `é${'ü'.repeat(50)}`]) {
    for (const columns of [23, 24, 50]) assert.equal(help(columns, text, text), help(columns, text, text, Before))
  }
}
export const anEndAtAnyWidth = () => {
  for (const width of [1, 2, 3]) {
    for (const text of [EMOJI.repeat(5), 'a' + EMOJI.repeat(4), 'a ' + EMOJI.repeat(4)]) {
      const lines = wrapped(text, width)
      whole(lines.join('\n'), text, EMOJI, !asked('wrap'))
    }
  }
}
export const ownTests = () => suite('test', ['--test', 'test/*.js'])
