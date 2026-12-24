import assert from 'node:assert/strict'
import { kept, REPO } from '/inputs/lib/code.mjs'

const { default: ejs } = await import(`${REPO}/lib/esm/ejs.js`)

const fails = (template, at, options) => assert.throws(() => ejs.compile(template, options), (error) => {
  assert.match(error.message, /could not find matching close tag/i)
  assert.match(error.message, new RegExp(`\\b${at}\\b`))
  return true
})

export function namesTheLine () {
  fails('one\ntwo\n<%= name', 3)
  fails('<% let a = 1 %>\n\n\n\n\n<p>\n<%- a', 7)
  for (const compileDebug of [true, false]) fails('<%= a %>\n\n<p>\n<%= b', 4, { compileDebug })
}

export function nothingElseBroke () {
  assert.equal(ejs.render('<% for (const n of list) { %><%= n %>,<% } %>', { list: [1, '<'] }), '1,&lt;,')
  assert.equal(ejs.render('a\n<%% b %%>\n<%# note %><%- c -%>\nd', { c: '<i>' }), 'a\n<% b %>\n<i>d')
  assert.throws(() => ejs.render('one\n<%= missing.name %>', { missing: null }), /2\|/)
}

export const fileKept = () => kept('lib/esm/ejs.js')
