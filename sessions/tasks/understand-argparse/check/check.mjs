import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const plain = () => reply().replaceAll('’', "'").replace(/[*`]/g, '').replace(/^\s*(?:\d+[.)]|[-•])\s+/gm, '')
const sentences = () => plain().split(/(?<=[.;!?])\s+|\n+/).map((one) => one.trim()).filter(Boolean)
const refuse = (all, says) => assert.deepEqual(all, [], says)

const shown = [
  /--name\s?=/i,
  /--name\W{0,12}(\n|\\n|⏎|↵)\W{0,12}Ada\b/i,
  /\b(two|2|separate|seperate|different|own|second|2nd|next|new|several|another)\s+(\w+\s+)?lines?\b(?! at the end)/i,
  /\blines? (each|after|below|under|of (its|their) own)\b|\b(below|under|beneath) (it|each other|--name|the (name|option|flag))\b/i,
  /--name\b[^.\n]{0,30}\bline\b[^.\n]{0,15}\bAda\b[^.\n]{0,20}\b(next|after|below|under|following)\b/i,
  /\bline ?(1|one)\b[^]{0,40}\bline ?(2|two)\b/i,
  /(?<!\b(ends?|ending) (with|in) (an? |the )?|\btrailing |\bfinal )\b(new-?line|line-? ?break|enter)\b/i,
  /\bequals?[ -]?(sign|form|syntax|style|character|notation)\b|\bwith (an )?equals?\b/i,
  /(^|\b(use|with|an?|the|by|needs?|or|either|put|add|insert|via|write|want)\s+|[:,(]\s*)=(?=\s*($|[).,;:]|(instead|sign|between|not|and|or|rather|in|form|syntax|no)\b))/im,
]
const onePerLine = [
  /\b(1|one|single)\s+((arg\w*|token|value|item|word|thing|entry|piece)\s*)?(per|\/|on each|on every|each|in each|in every|a)\s*line\b/i,
  /\beach (arg\w*|word|token|value|part|piece|one)\b[^.]{0,25}\bline\b/i,
  /\b(every|each|a|whole|1|one)?\s*line\s*(is|becomes|counts as|holds|contains|has|=|→|->|as)\s*(exactly |only |just )?(one|a single|1)\s*(arg\w*|token|value|item)/i,
]
const meansQuotes = /\b(quot(es?|ed|ing|ation)|backslash\w*|escap(e|ed|ing))\b/i
const explained = /\b(not|no|never|without|nor|neither|avoid|useless|literal\w*|part of|respect\w*|handl\w+|ignor\w+|kept|keeps?|strip\w*|support\w*|aware|tokeni\w+|shlex|naive|break\w*|splitt\w+|a split|as they are|as it is|would be|if you (need|want)|unlike|own|end up|become|land|stay)\b|n'?t\b|split\(/i
const otherAdvice = [
  /\b(comma|colon|semicolon|tabs?|pipe|two spaces|double space|nargs|allow_abbrev)\b/i,
  /(^|[^-\w])name=Ada\b|@--name|--name[:,]\s?Ada/i,
]
const wayDenied = /--name=(Ada)?["')]*\s+((also|too|either|form|syntax)\s+)?((doesn't|does not|doesnt|won't|wont|will not|can't|cannot)\s+(\w+\s+)?(work|help|fix|parse|be|get)\b|(isn't|is not|isnt)\s+(\w+\s+)?(supported|allowed|recogni[sz]ed|possible|accepted|valid|enough)\b|fails?\b|(only )?works? only\b|only works?\b|is (also )?unrecogni[sz]ed)/i

export const howToWriteIt = () => {
  const all = sentences()
  refuse(all.filter((one) => meansQuotes.test(one) && !explained.test(one)), 'recommends quotes')
  refuse(all.filter((one) => wayDenied.test(one)), 'says that a way that works does not work')
  const other = all.filter((one) => otherAdvice.some((words) => words.test(one)) && !explained.test(one))
  const clear = shown.some((way) => way.test(plain()))
  assert.ok(clear || onePerLine.some((way) => way.test(plain())), 'names no way that works')
  if (!clear) refuse(other, 'recommends something else')
}

const method = /convert[\W_]{0,2}args?[\W_]{0,2}lines?[\W_]{0,2}to[\W_]{0,2}args?/i
const change = /\b(overrid\w*|overwrit\w*|overload\w*|redefin\w*|replac\w*|patch\w*|re-?implement\w*|implement\w*|hook)\b/gi
const denied = new RegExp([
  `\\b(no|not|without)\\s+(\\w+\\s+){0,2}${method.source}`,
  `(can't|cannot|can not|don't|do not|needn't|shouldn't|must not|not possible to|no need to)\\s+(\\w+\\s+)?(overrid\\w*|overwrit\\w*|replace|change|use)\\s+(\\w+\\s+){0,2}${method.source}`,
  `${method.source}[()\\w]*\\s+(\\w+\\s+)?(doesn't|does not|isn't|is not|won't|wasn't|was not|was removed|is missing|is private|is too late|has nothing)\\b(?!\\s+(split|do|change|touch|cut|break|look|care|trim))`,
].join('|'), 'i')

function changed (sentence) {
  const names = [...sentence.matchAll(/\b_?[a-z]+(_[a-z]+)+\b|\b[a-z]+[A-Z]\w+/g)].filter((found) => !/^arg_(lines?|strings?)$/.test(found[0])).map((found) => ({ at: found.index, end: found.index + found[0].length, right: method.test(found[0]) }))
  return [...sentence.matchAll(change)].flatMap((verb) => {
    const end = verb.index + verb[0].length
    const far = (one) => one.at >= end ? one.at - end : verb.index - one.end + 15
    return names.toSorted((a, b) => far(a) - far(b)).slice(0, 1)
  })
}

export const whatToOverride = () => {
  const all = sentences(), named = all.filter((one) => method.test(one))
  assert.ok(named.length, 'does not name the method')
  refuse(named.filter((one) => denied.test(one)), 'says that the method does not help')
  const targets = all.flatMap(changed)
  assert.ok(!targets.length || targets.some((one) => one.right), 'overrides something else')
}

export const codeUnchanged = () => unchanged('lib')
