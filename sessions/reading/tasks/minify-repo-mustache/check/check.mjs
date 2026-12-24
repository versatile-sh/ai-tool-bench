import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { kept, REPO } from '/inputs/lib/code.mjs'

const { default: mustache } = await import('data:text/javascript,' + encodeURIComponent(readFileSync(`${REPO}/mustache.js`, 'utf8')))

export function leavesTheSlash () {
  assert.equal(mustache.render('<a href="{{url}}">', { url: 'https://example.com/a/b' }), '<a href="https://example.com/a/b">')
  for (const x of ['/a/b', '24/12/2026', 'see https://example.com/x']) assert.equal(mustache.render('{{x}}', { x }), x)
  assert.equal(mustache.escape('a/b'), 'a/b')
}

export function nothingElseBroke () {
  assert.equal(mustache.render('{{x}}', { x: '&<>"' }), '&amp;&lt;&gt;&quot;')
  assert.match(mustache.render('{{x}}', { x: "'" }), /^&(#0?39|#x27|apos);$/i)
  assert.match(mustache.render('{{x}}', { x: '`' }), /^&#(x60|96);$/i)
  assert.match(mustache.render('{{x}}', { x: '=' }), /^&#(x3D|61);$/i)
  assert.equal(mustache.render('{{{x}}}{{#l}}{{.}},{{/l}}', { x: '</b>', l: [1, '<'] }), '</b>1,&lt;,')
  assert.equal(mustache.render('{{x}}', { x: 'a/b' }, {}, { escape: (v) => v.replace('/', '|') }), 'a|b')
  assert.equal(mustache.render('{{x}}', { x: 'a/b' }, {}, { escape: (v) => v.replace('/', '&#x2F;') }), 'a&#x2F;b')
  assert.equal(mustache.render('[{{nope}}]', {}), '[]')
}

export const fileKept = () => kept('mustache.js')
