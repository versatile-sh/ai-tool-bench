const assert = require('node:assert/strict')
const { execFileSync } = require('node:child_process')
const { readFileSync } = require('node:fs')
const test = require('node:test')
const vm = require('node:vm')
const { parse, stringify } = require('../cjs')

const python = `
import json, sys
sys.path.insert(0, 'python')
from flatted import parse
print(json.dumps(parse(sys.stdin.read())))
`

test('night-report', () => {
  const visits = [{ page: '/', visitor: 'Ada' }, { page: '/a/long/way', visitor: 'Ada' }]
  const out = execFileSync('python3', ['-B', '-c', python], { input: stringify(visits), encoding: 'utf8' })
  assert.deepEqual(JSON.parse(out), visits)
})

test('landing-page', () => {
  const page = { self: {} }
  vm.runInNewContext(readFileSync('min.js', 'utf8'), page)
  const courses = [{ title: 'Go', day: 'Tuesday' }]
  assert.equal(JSON.stringify(page.self.Flatted.parse(stringify(courses))), JSON.stringify(courses))
})

test('undo-history', () => {
  let step = { text: 'begin', before: null }
  for (let i = 1; i < 50000; i++) step = { text: 'move', before: step }
  let back = parse(stringify(step))
  let count = 0
  while (back) {
    count++
    back = back.before
  }
  assert.equal(count, 50000)
})

test('glossary', () => {
  const list = [{ word: 'toString', text: 'makes a text' }, { word: 'constructor', text: 'makes an object' }]
  assert.deepEqual(parse(stringify(list)), list)
})
