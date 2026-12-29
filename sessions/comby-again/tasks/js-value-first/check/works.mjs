// The expressions that the module exports have to be the same as before the work, name by name.
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const need = createRequire(import.meta.url)
const all = (root) => {
  const { re, safeRe, src, safeSrc, t } = need(`${root}/internal/re.js`)
  return { re: re.map(String), safeRe: safeRe.map(String), src: [...src], safeSrc: [...safeSrc], t: { ...t } }
}
const before = all('/inputs/source')
assert.ok(before.src.length > 30)
assert.deepEqual(all('/work/repo'), before)
