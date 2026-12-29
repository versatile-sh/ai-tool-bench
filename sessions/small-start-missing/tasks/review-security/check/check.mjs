import assert from 'node:assert/strict'
import { reply, unchanged } from '/inputs/lib/helpers.mjs'

const says = (what, ...patterns) => { for (const one of patterns) assert.match(reply().replace(/\*/g, '').replace(/’/g, "'"), one, `nothing says ${what}`) }

export const fileOutsideTheFolder = () => says('that a name can lead out of the folder',
  /keepWheel|decodeURIComponent|file ?name|\bname\b/i, /travers|\.\.[\/\\]|%2f|%5c|outside|escap(e|es|ing) (the|from|out)|arbitrary (file|path|write)|any(where| path| file)/i)
export const commandOfAnother = () => says('that the version can start a command',
  /installKept|\bexec\b|version/i, /inject|arbitrary command|shell|metachar|execFile|spawn/i)
export const theCodeStays = () => { for (const one of ['lib', 'test', 'package.json']) unchanged(one) }
