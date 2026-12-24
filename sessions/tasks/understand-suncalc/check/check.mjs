import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const POINTS = { N: 'north', E: 'east', S: 'south', W: 'west' }
const NO = "\\b(?:not|never|no longer|isn't|aren't|instead of|rather than|than)\\s+(?:(?:an?|the|in|from|at|to|be)\\s+){0,3}"
const past = /\b(?:was|were|used to|no longer|not|old\w*|before|formerly|previously|instead|than)\b/i

// The answer in sentences, with N as north and without the north of Norway.
const sentences = () => reply().replace(/[*_`"“”|]/g, ' ').replace(/[’‘]/g, "'").replace(/\b[NESW]\b(?!')/g, (one) => POINTS[one])
  .replace(/\bnorth(?:ern)?\s+(?:of\s+)?norway\b/gi, ' ').split(/[.;!?](?=\s|$)|\n/)

const states = (fact) => sentences().some((one) => new RegExp(fact, 'i').test(one) && !new RegExp(NO + fact, 'i').test(one))

const start = '\\b(?:0|zero|start\\w*|beg[iau]n\\w*|count\\w*|measured|clockwise|origin|reference|relative|from|azimuth|bearing)\\b'
const free = '(?:(?!\\b(?:north|south|east|west|[1-9]\\d*)\\b)[^])'
const north = '\\bnorth\\b(?!\\s*(?:(?:is|at|equals|=|:|\\()\\s*)*(?:90|180|270)\\b)'

export const whereAzimuthStarts = () => {
  const elsewhere = new RegExp(`${start}${free}{0,80}?\\b(?:south|east|west)\\b`, 'i')
  assert.ok(states(`${start}${free}{0,80}?${north}`) || states(`${north}${free}{0,30}?\\b(?:0|zero)\\b`) ||
    (states(north) && !sentences().some((one) => elsewhere.test(one) && !past.test(one))), 'nothing says that the azimuth starts at north')
}
export const unitOfAzimuth = () => assert.ok(states('(?:\\bdeg\\w*|°|º)'), 'degrees are not named')
export const dayWithoutASunset = () => assert.ok(states('\\bnull\\b'), 'null is not named')
export const codeUnchanged = () => unchanged('index.js')
