import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const CONNECTION = '(?:connections?|sockets?|parallel|simultaneous\\w*|concurrent\\w*|at once|at the same time)'
const MAIL = '(?:e-?mails?|mails?|messages?|invoices?|newsletters?|closed|closes|replaced|recycled|per connection|each|over one|over it)'

const text = () => reply().replace(/[*`"“”]/g, ' ').replace(/[’‘]/g, "'")
  .replace(/\bfive\b/gi, '5').replace(/\b(?:an? |one )?hundred\b/gi, '100').replace(/\b(?:not|never|instead of|rather than)\s+(?:(?:an?|the|just|only)\s+)?(?:5|100)\b/gi, ' ')

// Says whether the first number after the kind, or the number right before it, is the wanted one.
function counts (want, kind, other) {
  const free = `(?:(?!${other}\\b|\\b\\d)[^.;\\n]){0,60}?`
  const links = [`${kind}\\b${free}\\b${want}\\b(?!\\s+(?:\\w+\\s+){0,2}${other}\\b)`, `\\b${want}\\b${free}${kind}\\b`]
  return links.some((one) => new RegExp(one, 'i').test(text()))
}
const inThisOrder = () => /\b5\b\W+(?:and\W+)?100\b/i.test(text())

export const connectionsAtOnce = () => assert.ok(inThisOrder() || counts(5, CONNECTION, MAIL), 'the 5 connections are not named')
export const mailsForEachConnection = () => assert.ok(inThisOrder() || counts(100, MAIL, CONNECTION), 'the 100 mails are not named')
export const namesOfTheOptions = () => {
  for (const name of ['maxConnections', 'maxMessages']) assert.match(reply(), new RegExp(`\\b${name}\\b`, 'i'), `${name} is not named`)
}
export const codeUnchanged = () => unchanged('lib')
