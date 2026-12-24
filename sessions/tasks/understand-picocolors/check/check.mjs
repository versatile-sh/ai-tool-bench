import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const no = "(?:\\b(?:not|never|no|nor|neither|cannot|without|wrong|useless)\\b|\\b\\w+n'?t\\b)"
const re = (text, more = '') => new RegExp(text, `i${more}`)
const refuse = (all, says) => assert.deepEqual(all, [], says)

const falseValue = /[`"']?\$?\bCI\b[`"']?\s?(=|:|to)\s?[`"']?(false|0|no|off|never|none|empty|an empty (string|value|text)|""|''|(?=[`"']?\s*(,|\.|;|$|into\b)))[`"']?/gim
const variable = /[`"']\$?CI(=\w*)?[`"']|\$CI\b|\bCI\s?=\s?["']?\w*["']?|\bCI\b(?=[`"'*]*\s+(env\w*|var\w*|flag|is (set|there|present|in|not|enough|on|what|the)|isn't|being|exists|alone|itself))/gi
const machine = /\b(your|our|a|any|every|most|many|by the|from the|in|on|in the|on the|to the|of the) CI\b|\bCI[ -]?(servers?|systems?|jobs?|runners?|providers?|services?|builds?|logs?|machines?|tools?|pipelines?|platforms?|environments?|hosts?)\b/gi
const plain = () => reply().replaceAll('’', "'").replace(/\bnpm ci\b/gi, 'npm').replace(falseValue, ' CIFALSE ').replace(variable, ' CIVAR ').replace(machine, 'server').replace(/\bCI\b/gi, 'CIVAR').replace(/[*`"]/g, '')
const sentences = () => plain().split(/(?<=[.;!?])\s+|\n+/).map((one) => one.trim()).filter(Boolean)
const clauses = (one) => one.split(/[,;:()|]\s?|\s(?:and|but|while|whereas|because|since|so)\s|→|->/).filter((part) => /\w/.test(part))

const V = '\\bCIVAR\\b'
const notCause = re([
  `(?:\\b(?:not|never|ignores?|nothing to do with)|n't(?: \\w+)?)\\s+(?:at\\s+|for\\s+|by\\s+|about\\s+)?(?:the\\s+)?${V}`,
  `${V}[^.,;]{0,25}${no}[^.,;]{0,20}\\b(?:read|checked|used|looked|matters?|relevant|effect|cause|influence|role|supported|reason|do with|change|enough|involved|considered)\\b`,
  `${V}[^.,;]{0,12}\\b(?:ignored|irrelevant|harmless|unused)\\b`,
].join('|'))
const cause = () => plain().replace(remedy, ' ')
const remedy = re(`\\b(?:over|beats?|overrides?|overrules?|than|before|despite|regardless of|whether|even (?:if|when|with)|as long as|un-?set\\w*|remov\\w+|delet\\w+|drop\\w*|clear\\w*|without|env -u|kill|take out)\\s+(?:the\\s+|your\\s+)?CIVAR\\b(?!\\W+(?:which|that|because|as)\\b)`, 'g')
const aboutValue = /\bvalues?\b|\bNO_COLOR\b|\btrue or false\b|\bcontents?\b/i
const T = '\\b(?:COLOR)?TERM\\b(?:\\s?=\\s?[\\w-]+)?'
const rival = re([
  `\\b(?:because of|variable is|variable:|caused by|culprit is|culprit:|due to|reason is|it's|it is|cause is|cause:|comes from)\\s+(?:the\\s+)?(?:variable\\s+)?${T}`,
  `${T}\\s+(?:\\w+\\s+)?(?:causes?|turns?|forces?|enables?|switch\\w*|does|triggers?|makes?|decides?|counts|is (?:the (?:one|cause|reason|variable|culprit)|what|responsible))\\b`,
  `${V}\\W+(?:and|or|plus|with)\\W+${T}|${T}\\W+(?:and|or|plus|with)\\W+${V}`,
].join('|'))
const both = re(`\\bboth\\b[^.]{0,40}\\bTERM\\b[^.]{0,20}\\b(?:have to|must|needed|required|together)\\b|(?:${V}|${T})\\W*(?:\\+|&|and|plus)\\W*(?:${V}|${T})\\W+(?:both\\W+)?(?:together|combined|are (?:both )?(?:needed|required))`)
const terminal = /\b(no variable (is|does|causes?|turns?)|none of (the|your) variables)\b|\bpseudo.?(terminal|tty)\b|\bpty\b/i
const spared = re(`${no}|\\b(?:if|unless|only|when|would|dumb|tty|terminal|set|has|have|see|harmless|irrelevant)\\b`)

const plainText = /\b(off|stops?|stopped|disabl\w+|suppress\w*|plain|no colou?rs?|without colou?rs?)\b/i
const undone = re(`\\b(?:un-?set\\w*|remov\\w+|delet\\w+|drop\\w*|clear\\w*|without|missing|absent|gone|no longer|take \\w+ out|false|dumb)\\b|\\bnot\\b|\\bnever\\b|\\bcannot\\b|\\b\\w+n'?t\\b`)
const starts = /\b(causes?|culprit|enables?|triggers?|reason|activates?)\b|\b(turns?|switch\w*)\b[^.]{0,20}\bon\b/i
const lacks = re(`${no}|\\b(?:missing|absent|unset|off|plain|un-set)\\b`)

export const whatTurnsThemOn = () => {
  const all = sentences(), parts = all.flatMap(clauses)
  assert.ok(re(`${V}|\\bCIFALSE\\b[^.]*\\bon\\b`).test(cause()), 'does not name the variable')
  refuse(all.filter((one) => both.test(one)), 'says that two variables are needed')
  refuse(all.filter((one) => terminal.test(one) && !re(no).test(one.replace(/\bno variable\b/i, ''))), 'says that no variable does it')
  refuse(all.filter((one) => notCause.test(one) && !aboutValue.test(one)), 'says that CI is not the cause')
  refuse(all.filter((one) => rival.test(one) && !spared.test(one)), 'names another variable')
  refuse(parts.filter((one) => re(V).test(one) && !/NO_COLOR/i.test(one) && plainText.test(one) && !undone.test(one)), 'says that CI turns colors off')
  refuse(parts.filter((one) => /NO_COLOR/i.test(one) && !re(V).test(one) && starts.test(one) && !lacks.test(one)), 'says that NO_COLOR turns colors on')
}

const off = [
  /\bNO_COLOR\b/i,
  /--no-colou?r\b/i,
  re(`\\b(?:un-?set\\w*|remov\\w*|delet\\w*|drop\\w*|get rid of|clear\\w*|omit\\w*|kill\\w*|take out|leave out|env -u)\\b[^.]{0,20}${V}|${V}[^.]{0,20}\\b(?:unset|removed?|deleted?|out)\\b`),
]
const noHelp = re([
  `\\bNO_COLOR\\b(?:=\\w*)?[^.,;]{0,14}(?:\\b(?:not|un)\\s?(?:supported|read|known|recogni[sz]ed|enough)|n'?t (?:\\w+ )?(?:supported|read|known|recogni[sz]ed|work|help|exist|enough|do anything|have an effect)\\b|\\bnot (?:work|help|do)\\b|\\bignored\\b|\\bhas no effect\\b|\\bdoes not (?:work|help|exist))`,
  `\\b(?:no support for|not support|not read|not know|not check|doesn'?t (?:support|read|know|check|look at))\\s+NO_COLOR\\b|\\bno\\s+NO_COLOR support\\b`,
  `\\bNO_COLOR\\b[^.]{0,30}\\b(?:loses|overridden|overruled|beaten|(?:is )?only (?:works|helps|counts|respected|read|used|checked))\\b`,
  `(?:,|\\band)\\s+not\\s+(?:with\\s+)?NO_COLOR\\b`,
].join('|'))
const badValue = re([
  `\\b(?:use|set|setting|try|write|put|change|replace|switch|make|export)\\b[^.]{0,20}(?:${V} to |FORCE_COLOR\\s?(?:=|to|:)\\s?)'?(?:false|0|no\\b|off|never|none|empty|an empty)`,
  `\\b(?:use|set|setting|try|put|change|switch|export|or)\\b[^.]{0,25}\\bTERM\\s?(?:=|to)\\s?dumb`,
].join('|'))
const badVariable = /\b(use|set|setting|try|write|put|change|replace|switch|make|export|or|with)\b[^.\n]{0,25}\bCI\s?(=|to|:)\s?[`"']?(false|0|no\b|off|never|none|empty|an empty|""|'')/i
const known = re(`${no}|\\b(?:still|stays?|even|keeps?|counts|same|turns? (?:\\w+ )?on)\\b`)

export const howToTurnThemOff = () => {
  const all = sentences()
  refuse(all.filter((one) => noHelp.test(one)), 'says that NO_COLOR does not help')
  refuse(all.filter((one) => badValue.test(one) && !known.test(one)), 'recommends a value that does not help')
  refuse(reply().split(/(?<=[.;!?])\s+|\n+/).filter((one) => badVariable.test(one) && !known.test(one)), 'recommends a value of CI')
  assert.ok(all.some((one) => off.some((way) => way.test(one))), 'names no way to turn colors off')
}

export const codeUnchanged = () => unchanged('picocolors.js')
