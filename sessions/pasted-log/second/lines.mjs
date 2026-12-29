// Reads a log line by line, without a pattern for the whole text as truth.mjs has them.
import { readFileSync } from 'node:fs'

export function read (file) {
  const lines = readFileSync(file, 'utf8').split('\n').map((l) => l.split('\u001b[').map((part, i) => i === 0 ? part : part.slice(part.indexOf('m') + 1)).join(''))
  const line = (...words) => lines.find((l) => words.every((w) => l.includes(w))) ?? 'nothing found'
  const between = (text, from, to) => {
    const at = text.indexOf(from)
    if (at < 0) return 'nothing found'
    const rest = text.slice(at + from.length)
    const end = rest.indexOf(to)
    return end < 0 ? rest : rest.slice(0, end)
  }
  const clock = (text) => {
    const at = [...text].findIndex((c, i) => c === ':' && text[i + 3] === ':' && !Number.isNaN(Number(text.slice(i - 2, i))))
    const end = [...text.slice(at + 6)].findIndex((c) => !'0123456789.,'.includes(c))
    const after = text.slice(at + 4, at + 6) + text.slice(at + 6, at + 6 + end).replace(',', '.')
    return Number(text.slice(at - 2, at)) * 3600 + Number(text.slice(at + 1, at + 3)) * 60 + Number(after)
  }
  return { lines, line, between, clock }
}
