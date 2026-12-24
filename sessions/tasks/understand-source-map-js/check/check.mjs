import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const NUMBER = { 0: 0, zero: 0, 1: 1, one: 1 }
const LINE = 'lines?'
const COLUMN = 'col(?:umn)?s?'
const denied = /\b(?:not|never|no longer|instead of|rather than|than)\s+(?:(?:count\w*|start\w*|beg[iau]n\w*|from|at|an?|the|in|be)\s+){0,3}(?:0|1|zero|one)\b(?:[- ](?:based|indexed))?/gi
const shift = /(?:\b(?:subtract\w*|minus|tak(?:e|ing)(?: away)?|add\w*|plus|by|off|less)|[-+−])\s*(?:1|one)\b(?!\W?(?:based|indexed))|\b(?:1|one)\s+(?:less|lower|more|higher|off|too)\b/gi

const text = () => reply().replace(/[*`"“”|]/g, ' ').replace(/[’‘]/g, "'").replace(denied, ' ').replace(/\b(?:the|first|next|nearest|each|every|which|this|that|other) one\b/gi, ' ')

// Says whether a number that belongs to the kind, after it or right before it, is the wanted one.
function countsFrom (first, kind, other, said) {
  const number = '\\b(0|1|zero|one)\\b'
  const links = [`\\b${kind}\\b(?:(?!\\b${other}\\b)[^]){0,120}?${number}`, `${number}[- ]?(?:based|indexed)?\\s+(?:(?:for|in|with|the|generated|original|source)\\s+){0,3}${kind}\\b`]
  return links.some((one) => [...said.matchAll(new RegExp(one, 'gi'))].some((link) => NUMBER[link[1].toLowerCase()] === first))
}

const inThisOrder = () => /\blines?\b\W+(?:and\W+|or\W+)?(?:the\W+)?col(?:umn)?s?\b[^.;\n]{0,40}?\b(?:1|one)\b\W+(?:based\W+)?(?:and\W+)?(?:from\W+)?\b(?:0|zero)\b/i.test(text())

export const howLinesAreCounted = () => assert.ok(inThisOrder() || countsFrom(1, LINE, COLUMN, text()), 'nothing says that lines count from 1')
export const howColumnsAreCounted = () => assert.ok(inThisOrder() || countsFrom(0, COLUMN, LINE, text().replace(shift, ' ')), 'nothing says that columns count from 0')
export const mappingAfterTheColumn = () => {
  const said = reply().replace(/\b(?:not|never|no|instead of|rather than|than)\W+(?:\w+\.)?least_upper_bound\b/gi, ' ')
  assert.match(said, /\bleast[\s_]*upper[\s_]*bound\b|\bbias\b[^.;\n]{0,40}?\b2\b/i, 'LEAST_UPPER_BOUND is not named')
}
export const codeUnchanged = () => ['lib', 'source-map.js'].forEach(unchanged)
