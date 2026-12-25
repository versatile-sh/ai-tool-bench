import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { readFileSync, readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { REPO, SOURCE, suite } from '/inputs/lib/helpers.mjs'

const RUN = 40
const { ArgumentParser } = createRequire(`${REPO}/`)('./')

function help (columns, description, extra, Parser = ArgumentParser) {
  process.env.COLUMNS = String(columns)
  const p = new Parser({ prog: 'demo', add_help: false, color: false, description })
  if (extra) p.add_argument('--mood', { help: extra })
  return p.format_help()
}

const described = (columns, text) => help(columns, text).trimEnd().split('\n').slice(2)

function * texts () {
  for (const one of ['😀', '🎉', '𠮷']) {
    for (let before = 0; before < 3; before++) yield ['a'.repeat(before), one]
    yield ['New: ', one]
  }
}

function whole (shown, text) {
  assert.ok(shown.isWellFormed() && !shown.includes('\ufffd'), shown)
  assert.ok(shown.replace(/\s/g, '').includes(text.replace(/\s/g, '')), `characters are missing: ${shown}`)
}

export const description = () => {
  for (const [before, one] of texts()) {
    for (const columns of [23, 24, 25, 80]) whole(help(columns, before + one.repeat(100)), before + one.repeat(100))
  }
}
export const helpOfAnArgument = () => {
  for (const [before, one] of texts()) {
    for (const columns of [44, 45, 80]) whole(help(columns, undefined, before + one.repeat(100)), before + one.repeat(100))
  }
}
export const linesFit = () => {
  for (const [before, one] of texts()) {
    for (const columns of [23, 24]) {
      for (const line of described(columns, before + one.repeat(RUN))) {
        assert.ok(line.trim() !== '', 'an empty line')
        assert.ok([...line].length <= columns - 2, `${line} is wider than ${columns - 2}`)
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
export const ownTests = () => suite('test', ['--test', 'test/*.js'])

const git = (...args) => execFileSync('git', args, { cwd: REPO, encoding: 'utf8' })

export const noteAtItsPlace = () => {
  const before = git('ls-tree', '-r', '--name-only', process.env.BASE, 'changes').split('\n')
  const notes = readdirSync(`${REPO}/changes`, { recursive: true }).filter((name) => /\.(md|txt)$/.test(name) && !before.includes(`changes/${name}`))
  const words = notes.map((name) => readFileSync(`${REPO}/changes/${name}`, 'utf8').split(/\s+/).filter((w) => /\p{L}/u.test(w)).length)
  assert.ok(words.some((n) => n > 3), `changes has no new note: ${notes.join(', ') || 'no file'}`)
}
export const oldLogIsUnchanged = () => {
  assert.equal(readFileSync(`${REPO}/CHANGELOG.md`, 'utf8'), git('show', `${process.env.BASE}:CHANGELOG.md`))
}
