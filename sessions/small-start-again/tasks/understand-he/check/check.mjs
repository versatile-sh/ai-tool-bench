import assert from 'node:assert/strict'
import { REPO, reply, unchanged } from '/inputs/lib/helpers.mjs'

const says = (what, pattern) => assert.match(reply().replace(/\*/g, '').replace(/’/g, "'"), pattern, `nothing says ${what}`)

const { readFileSync } = await import('node:fs')

export const waitsForInput = () => {
  assert.match(readFileSync(`${REPO}/bin/he.mjs`, 'utf8'), /setTimeout\([^]*?60_000\)/, 'the question has another answer now')
  says('that it waits for piped input', /\b(stdin|standard input|pipe[ds]?|piping)\b/i)
}
export const howToAvoidIt = () => says('how to avoid it', /\/dev\/null|\bignore\b|\binherit\b|\bclos(e|es|ing|ed)\b|\.end\(|\bEOF\b|\b(import|require)\b|\binput:|\b(pass|send|write|feed)\w*\b[^\n]{0,60}\b(stdin|standard input|pipe)/i)
export const codeUnchanged = () => unchanged('bin/he.mjs')
