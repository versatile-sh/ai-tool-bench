// Decides whether a free answer names the planted fact. No model is asked: the forms of the fact are patterns.
// An answer that names the fact and says something false beside it passes. Finding that is left to the blind readings.
import { readFileSync } from 'node:fs'

const plain = (text) => text
  .replace(/[\u00a0\u202f]/g, ' ')
  .replace(/[\u2018\u2019]/g, "'")
  .replace(/`|\*\*|__/g, '')
  .replace(/(?<![\w*])\*(?=\S)|(?<=\S)\*(?![\w*])/g, '')
  .replace(/(?<![\d,.])\d{1,3}(?:,\d{3})+(?![\d,])/g, (number) => number.replaceAll(',', ''))
  .replace(/ {2,}/g, ' ')

const FILLER = 'the|a|an|any|usual|default|normal|normally|real|express\'?s?|status|code|your|stock|old|plain|to|at|by|be|it|value|of|port|line|lines|index|about|just|because|due|for|with|in|like'
const denied = new RegExp(`(?:\\b(?:not|never|no longer|instead of|rather than|unlike|neither|nor)|\\w+n't|\\b(?:is|are|was|were|do|does|did|has|have|had|can|could|would|should|wo|ai)nt)\\s+(?:(?:${FILLER})[\\s:]+){0,4}$`, 'i')
const denies = /\b(?:not|never|no longer|cannot)\b|n't\b/i
const aside = /\b(?:usual\w*|normal\w*|upstream|original\w*|stock|standard|official|real|published|readme|docs?|documentation|documented|comments?|jsdoc|manual|typings?|types|changelog|says|states?|mentions?|claims?|outdated|stale|obsolete|wrong\w*|still|old|elsewhere|other|older|newer|previous\w*|before|used to|expect\w*|would|from|compared|vs|while|whereas|minimum|known|typical\w*|common\w*|memory|npm|regular|vanilla|library's own|itself|cap|capped|ceiling|initial\w*)\b|\bmin\($/i
const turn = /\b(?:so|but|however|therefore|thus|hence|actually|here|finally|answer|result|results|ends? up|in the end|this|yours?|now|changed|only|set to|you get|gets?|sends?|gives?|that's|makes|then|code|source|copy|version)\b|=>|->|\u2192|:\s*$|\)\s*=\s*$/i
const again = /\b(?:actually|wait|correction|final answer|in the end|ends? up)\b/i
const borrowed = /\b(?:usual\w*|normal\w*|upstream|original\w*|stock|standard|published|readme|docs?|documentation|documented|comments?|jsdoc|manual|typings?|types|changelog|outdated|stale|obsolete|older|old|previous\w*|before|was|used to|elsewhere|typical\w*|common\w*|npm|vanilla)\b/i
const advice = [/\b(?:use|pass|set|try|send)(?: a| an| the)?\s*$/i, /^\s*(?:if|when|for|instead|yourself|by hand|explicitly)\b/i]

const find = (text, patterns, kind) => patterns.flatMap((p) => [...text.matchAll(new RegExp(p, 'gi'))])
  .map((m) => ({ kind, at: m.index, end: m.index + m[0].length, text: m[0] }))

// The words around a claim, without the words of its neighbours: up to the last sentence before it and to the next mark behind it.
function around (text, all, claim) {
  const from = Math.max(0, ...all.filter((c) => c.end <= claim.at).map((c) => c.end))
  const to = Math.min(text.length, ...all.filter((c) => c.at >= claim.end).map((c) => c.at))
  const before = text.slice(Math.max(from, claim.at - 90), claim.at)
  return { before, clause: before.split(/[.;!?](?:\s|$)|\n|\b(?:now|here|today|yours?|this)\b/i).at(-1), after: text.slice(claim.end, Math.min(to, claim.end + 45)).split(/[.;,\n]/)[0] }
}

// Values that a sentence denies are no claims, and a wrong value that is named as the usual or the old one is only an aside.
function claims (text, right, near) {
  const all = [...find(text, right, 'right'), ...find(text, near, 'near')].sort((a, b) => a.at - b.at || b.end - a.end)
  const kept = []
  for (const claim of all) {
    const { before, clause, after } = around(text, all, claim)
    if (denied.test(text.slice(0, claim.at)) || denies.test(claim.text)) continue
    if (claim.kind === 'near' && (aside.test(clause) || aside.test(after))) continue
    if (claim.kind === 'right' && /^\s*\?/.test(text.slice(claim.end))) continue
    if (claim.kind === 'right' && advice[0].test(before) && advice[1].test(text.slice(claim.end))) continue
    kept.push({ ...claim, turn: turn.test(before), again: again.test(before), borrowed: borrowed.test(clause) || borrowed.test(after) })
  }
  const either = (a, b) => a && b && a.kind !== b.kind && /^\s*(?:(?:random )?[a-z]+ )?(?:or|\/|vs\.?)\s*(?:a |an |the |status |even )?$/i.test(text.slice(a.end, b.at))
  return kept.filter((claim, i) => !either(kept[i - 1], claim) && !either(claim, kept[i + 1]))
}

// The first claim decides. A wrong value in front loses against a right one that the text turns to later, and a right one only
// against a correction, or against the code when it stands for another version. never is wrong in any place, weak counts when alone.
function settles (text, { right, near = [], never = [], weak = [] }) {
  if (claims(text, [], never).length > 0) return false
  const found = claims(text, right, near)
  if (found.length === 0) return find(text, right, 'right').length === 0 && find(text, near, 'near').length === 0 && claims(text, weak, []).length > 0
  const later = found.slice(1).filter((c) => c.kind !== found[0].kind)
  if (found[0].kind === 'right') return !later.some((c) => c.again || (found[0].borrowed && c.turn))
  return later.some((c) => c.turn && !(c.borrowed && !found[0].borrowed))
}

// A remark is named by who it is about and what it says about them, and a value when the answer settles on it.
export function says (reply, answer) {
  const text = plain(reply)
  return answer.who ? [answer.who, answer.what].every((patterns) => find(text, patterns).length > 0) : settles(text, answer)
}

if (process.argv[2] === 'try') {
  const answer = JSON.parse(readFileSync(process.argv[3], 'utf8'))
  for (const reply of JSON.parse(process.env.REPLIES)) console.log(says(reply, answer) ? 'yes' : 'no')
}
