// Reads a page as a list of tags and texts, one character after another, and finds things in that list.
import { readFileSync } from 'node:fs'

const named = { amp: '&', lt: '<', gt: '>', quot: '"', nbsp: ' ' }
const decode = (s) => s.replace(/&(#x[0-9a-f]+|#\d+|[a-z]+);/gi, (all, code) => {
  if (code[0] !== '#') return named[code.toLowerCase()] ?? all
  return String.fromCodePoint(code[1] === 'x' ? parseInt(code.slice(2), 16) : Number(code.slice(1)))
})

function tagAt (page, from) {
  let at = from + 1
  let quote = ''
  for (; at < page.length; at++) {
    const c = page[at]
    if (quote) quote = c === quote ? '' : quote
    else if ((c === '"' || c === "'") && page[at - 1] === '=') quote = c
    else if (c === '>') break
  }
  return { inside: page.slice(from + 1, at), end: at + 1 }
}

function attributes (inside) {
  const found = {}
  for (const [, name, double, single, bare] of inside.matchAll(/\s([^\s=/>]+)(?:=(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/g)) found[name] = decode(double ?? single ?? bare ?? '')
  return found
}

function tokens (page) {
  const list = []
  let at = 0
  while (at < page.length) {
    if (page.startsWith('<!--', at)) {
      at = page.indexOf('-->', at) + 3
    } else if (page[at] === '<' && /[a-z/!]/i.test(page[at + 1])) {
      const { inside, end } = tagAt(page, at)
      const close = inside.startsWith('/')
      const name = inside.slice(close ? 1 : 0).split(/[\s/]/)[0].toLowerCase()
      list.push({ name, close, attrs: close ? {} : attributes(inside) })
      at = end
      if (!close && (name === 'script' || name === 'style' || name === 'svg')) at = page.indexOf(`</${name}`, at)
    } else {
      const next = page.indexOf('<', at + 1)
      list.push({ text: decode(page.slice(at, next < 0 ? page.length : next)) })
      at = next < 0 ? page.length : next
    }
  }
  return list
}

const tidy = (s) => s.replace(/\s+/g, ' ').trim()

export function read (file) {
  const list = tokens(readFileSync(file, 'utf8'))
  const text = tidy(list.map((t) => t.text ?? '').join(''))
  const words = () => text.split(' ')
  const span = (from) => {
    const to = list.findIndex((t, i) => i > from && t.close && t.name === list[from].name)
    return list.slice(from + 1, to)
  }
  const spoken = (part) => tidy(part.map((t) => t.text ?? '').join(''))
  const starts = (name) => list.flatMap((t, i) => (t.name === name && !t.close ? [i] : []))
  const attrs = (name) => starts(name).map((i) => list[i].attrs)
  const tables = () => starts('table').map((i) => {
    const inside = span(i)
    const rows = []
    for (const [j, t] of inside.entries()) {
      if (t.close) continue
      if (t.name === 'tr') rows.push([])
      if (t.name === 'td' || t.name === 'th') {
        const end = inside.findIndex((u, k) => k > j && u.close && u.name === t.name)
        rows.at(-1).push(spoken(inside.slice(j + 1, end)))
      }
    }
    return rows
  })
  const rows = () => tables().flat()
  const after = (all, word, step = 1) => all[all.indexOf(word) + step]
  const linkOf = (label) => list[starts('a').find((i) => spoken(span(i)) === label)].attrs.href
  const option = (label) => list[starts('option').find((i) => {
    const next = list.slice(i + 1).find((t) => t.text && tidy(t.text))
    return next && tidy(next.text).startsWith(label)
  })].attrs.value
  const tagsOf = (table) => table.slice(1).map((r) => r[0])
  return {
    words,
    attrs,
    linkOf,
    option,
    rows,
    after,
    hidden: () => attrs('input').filter((a) => a.type === 'hidden').map((a) => `${a.name}=${a.value}`).join(' '),
    row: (first) => rows().find((r) => r[0] === first),
    rowStarting: (first) => rows().find((r) => r[0].startsWith(first)),
    rowSaying: (part) => rows().find((r) => r.some((c) => c.includes(part))),
    cellWith: (part) => rows().flat().find((c) => c.includes(part)),
    cellsAfter: (part) => {
      const row = rows().find((r) => r[0].includes(part))
      return row.slice(1)
    },
    names: (ending) => [...text.matchAll(new RegExp(`field's name "([a-z-]+)" ${ending}`, 'g'))].map((m) => m[1]).join(' '),
    edge: (from) => {
      const at = text.indexOf(`<< ${from}`)
      return [...text.slice(text.lastIndexOf('Edge(', at), at).matchAll(/"([a-z]+)"/g)].map((m) => m[1]).join(' ')
    },
    numberAfter: (first, key) => {
      const from = text.indexOf(`"benchmark": "${first}"`)
      return text.slice(text.indexOf(`"${key}":`, from)).match(/: ([0-9.]+)/)[1]
    },
    packageBefore: (line) => text.slice(0, text.indexOf(line)).match(/@[a-z-]+\/[a-z-]+@[0-9.]+-next\.\d+/g).at(-1),
    headingBefore: (line) => text.slice(0, text.indexOf(line)).match(/v\d+\.\d+\.\d+ - \d{4}/g).at(-1).split(' ')[0],
    withParameter: (parameter) => [...new Set([...text.matchAll(/\b([a-z_]+)\(([a-z_]+,[^()]*)\)/g)].filter((m) => m[2].includes(`${parameter}=`)).map((m) => m[1]))].join(' '),
    onlyInSecondTagTable: () => {
      const headed = (instrument) => {
        const at = list.findIndex((t) => t.text && t.text.includes(instrument))
        const before = list.slice(0, at).filter((t) => t.name === 'table' && !t.close).length
        return tagsOf(tables()[before])
      }
      const first = headed('resilience.polly.strategy.events')
      return headed('resilience.polly.strategy.attempt.duration').filter((tag) => !first.includes(tag)).join(' ')
    }
  }
}
