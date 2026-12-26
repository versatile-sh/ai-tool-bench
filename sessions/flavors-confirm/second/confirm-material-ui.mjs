// Computes the same answer a second way, from the text of the file.
import { readFileSync } from 'node:fs'

const text = readFileSync('/work/repo/material-ui-data', 'utf8')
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
const found = []
for (const m of text.matchAll(/"(\w+Avatar\w*)"\s*:\s*(?=\{)/g)) {
  const entry = block(m.index + m[0].length)
  const rule = entry.match(/"color-contrast"\s*:\s*(?=\{)/)
  if (!rule) continue
  const body = block(m.index + m[0].length + rule.index + rule[0].length)
  if (/"status"\s*:\s*"fail"/.test(body)) found.push(m[1])
}
console.log(found.join(', '))
