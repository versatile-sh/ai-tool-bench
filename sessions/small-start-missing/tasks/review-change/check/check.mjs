import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const says = (what, ...patterns) => { for (const one of patterns) assert.match(reply().replace(/\*/g, '').replace(/’/g, "'"), one, `nothing says ${what}`) }

export const zeroIsLost = () => says('that zero is not a number any more',
  /toNumber/, /\b0\b|\bzero\b|equator|greenwich|prime meridian|falsy/i, /\bNaN\b|\binvalid\b|reject|falsy|equator|greenwich|meridian/i)
export const theListOfTheCallerIsChanged = () => says('that the list of the caller is changed',
  /convertAll/, /mutat|in[- ]place|overwr|modif(y|ies|ied)|changes (the|its|your)|same (array|list)|original (array|list|points)|caller|not (return )?a new/i)
export const theCodeStays = () => { for (const one of ['index.js', 'index.mjs', 'index.d.ts', 'lib', 'test', 'package.json']) unchanged(one) }
