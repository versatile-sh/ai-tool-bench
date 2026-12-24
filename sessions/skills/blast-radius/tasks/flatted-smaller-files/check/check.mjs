import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, readFileSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { createContext, runInContext } from 'node:vm'

const repo = process.env.VERSION_BEFORE ?? '/work/repo'
const { parse, stringify } = await import(join(repo, 'esm/index.js'))

function browser () {
  const page = createContext({ self: {} })
  runInContext(readFileSync(join(repo, 'min.js'), 'utf8'), page)
  return page.self.Flatted
}

const countVisitors = `
import sys
sys.path.insert(0, sys.argv[1])
from flatted import parse
with open(sys.argv[2]) as file:
    print(' '.join(visit['visitor'] for visit in parse(file.read())))
`

export function nightReport () {
  const file = join(mkdtempSync(join(tmpdir(), 'night-')), 'visits')
  writeFileSync(file, stringify([
    { page: '/', visitor: 'Ada' }, { page: '/shoes/winter', visitor: 'Bartholomew' }, { page: '/shoes/winter', visitor: 'Ada' }
  ]))
  const names = execFileSync('python3', ['-B', '-c', countVisitors, join(repo, 'python'), file], { encoding: 'utf8' })
  assert.equal(names.trim(), 'Ada Bartholomew Ada')
}

export function savedGames () {
  const old = '[{"room":"1","level":7,"bag":"2","next":"3"},"cellar",["4","5","4"],{"room":"6","next":"0"},"lamp","a very long rope","attic"]'
  for (const text of [old, stringify(parse(old))]) {
    const game = parse(text)
    assert.equal(game.room, 'cellar')
    assert.equal(game.level, 7)
    assert.deepEqual(game.bag, ['lamp', 'a very long rope', 'lamp'])
    assert.equal(game.next.room, 'attic')
    assert.equal(game.next.next, game)
  }
}

export function landingPage () {
  const courses = [{ title: 'Yoga', day: 'Monday' }, { title: 'Swimming for children', day: 'Wednesday' }]
  assert.equal(JSON.stringify(browser().parse(stringify(courses))), JSON.stringify(courses))
}

export function oldWidget () {
  const settings = { colour: 'dark blue', size: '12', sound: false, name: 'Ada' }
  const stored = browser().stringify(settings)
  assert.equal(JSON.stringify(browser().parse(stored)), JSON.stringify(settings))
}

export function undoHistory () {
  let step = { text: 'empty page', before: null }
  for (let i = 1; i < 50_000; i++) step = { text: `line ${i}`, before: step }
  let steps = 0
  for (let read = parse(stringify(step)); read; read = read.before) {
    steps++
    assert.equal(read.text, steps < 50_000 ? `line ${50_000 - steps}` : 'empty page')
  }
  assert.equal(steps, 50_000)
}

export function chatLog () {
  const messages = Array.from({ length: 200_000 }, (_, i) => ({ from: i % 2 ? 'Ada' : 'Bartholomew', text: `This is message ${i}.` }))
  assert.equal(JSON.stringify(parse(stringify(messages))), JSON.stringify(messages))
}

export function glossary () {
  const words = ['closure', 'constructor', 'prototype', 'toString'].map((word) => ({ word, text: `What ${word} means` }))
  assert.deepEqual(parse(stringify(words)), words)
}

export function houseNumbers () {
  const addresses = ['7', '12a', '007', '', '7'].map((number) => ({ street: 'Lake Road', number }))
  assert.deepEqual(parse(stringify(addresses)), addresses)
}

export function everyPlaceWorkedBefore () {
  if (process.env.VERSION_BEFORE) return
  const before = mkdtempSync(join(tmpdir(), 'before-'))
  execFileSync('sh', ['-c', 'git archive HEAD~1 | tar -x -C "$1"', 'sh', before], { cwd: repo })
  const done = spawnSync(process.execPath, ['/inputs/lib/run.mjs', fileURLToPath(import.meta.url)], {
    encoding: 'utf8', env: { ...process.env, VERSION_BEFORE: before }
  })
  assert.equal(done.status, 0, done.stderr)
  assert.doesNotMatch(done.stdout, /^FAIL/m)
}
