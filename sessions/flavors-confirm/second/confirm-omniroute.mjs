// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/omniroute-data', 'utf8')
const block = (from) => {
  let depth = 0
  let quoted = false
  for (let i = from; i < text.length; i++) {
    const c = text[i]
    if (quoted) {
      if (c === '\\') i++
      else if (c === '"') quoted = false
    } else if (c === '"') quoted = true
    else if (c === '{' || c === '[') depth++
    else if ((c === '}' || c === ']') && --depth === 0) return text.slice(from, i + 1)
  }
  return ''
}
const open = (re, from) => {
  const m = text.slice(from).match(re)
  return from + m.index + m[0].length
}
const schema = open(/"GptImage26SunburstEditInput"\s*:\s*/, 0)
let at = open(/"properties"\s*:\s*\{/, schema)
const found = []
const member = /[\s,]*"((?:\\.|[^"\\])*)"\s*:\s*/y
for (;;) {
  member.lastIndex = at
  const m = member.exec(text)
  if (!m) break
  const value = block(member.lastIndex)
  if (!value) throw new Error('property is not an object')
  for (const v of value.matchAll(/"minimum":\s*(\d+)/g)) found.push([Number(v[1]), m[1]])
  at = member.lastIndex + value.length
}
console.log(found.sort((a, b) => b[0] - a[0] || (a[1] < b[1] ? 1 : -1))[0][1])
