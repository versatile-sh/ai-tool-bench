import { createHash } from 'node:crypto'

const names = { amp: '&', lt: '<', gt: '>', quot: '"', apos: "'", nbsp: '\u00a0' }

const decode = (text) => text.replace(/&(?:#x([0-9a-f]+)|#(\d+)|(\w+));/gi, (all, hex, decimal, name) =>
  name ? names[name] ?? all : String.fromCodePoint(hex ? parseInt(hex, 16) : Number(decimal)))

/** Reads a page like a browser: its tags with their attributes, the text of scripts and styles, and the words that a visitor sees. */
export function read(html) {
  const tags = []
  let words = '', at = 0
  while (at < html.length) {
    const next = html.indexOf('<', at)
    if (next < 0) break
    words += decode(html.slice(at, next))
    at = next
    if (html.startsWith('<!--', at)) {
      const end = html.indexOf('-->', at + 4)
      at = end < 0 ? html.length : end + 3
      continue
    }
    const open = /<(\/?)([a-z][^\s/>]*)|<[!?][^>]*>/iy
    open.lastIndex = at
    const found = open.exec(html)
    if (!found) {
      words += '<'
      at++
      continue
    }
    at = open.lastIndex
    if (!found[2]) continue
    const tag = { name: found[2].toLowerCase(), attributes: new Map(), text: '' }
    const attribute = /[\s/]*([^\s/>=][^\s/>=]*)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]*)))?/y
    for (attribute.lastIndex = at; ; ) {
      const pair = attribute.exec(html)
      if (!pair) break
      at = attribute.lastIndex
      const name = pair[1].toLowerCase()
      if (!tag.attributes.has(name)) tag.attributes.set(name, decode(pair[2] ?? pair[3] ?? pair[4] ?? ''))
    }
    const close = html.indexOf('>', at)
    at = close < 0 ? html.length : close + 1
    if (found[1]) continue
    tags.push(tag)
    if (tag.name === 'script' || tag.name === 'style') {
      const end = new RegExp(`</${tag.name}(?=[\\s/>])`, 'ig')
      end.lastIndex = at
      const until = end.exec(html)?.index ?? html.length
      tag.text = html.slice(at, until)
      at = until
    }
  }
  return { tags, words: words + decode(html.slice(at)) }
}

/** Says whether the rules that came with a page let one of its own scripts or styles run. */
export function allowed(rules, tag, kind) {
  for (const rule of (rules ?? '').split(',').filter(Boolean)) {
    const lists = new Map(rule.split(';').map((part) => part.trim().split(/\s+/)).map(([name, ...sources]) => [name.toLowerCase(), sources]))
    const list = lists.get(`${kind}-${tag.attributes.has('style') ? 'attr' : 'elem'}`) ?? lists.get(kind) ?? lists.get('default-src')
    if (!list) continue
    const strict = list.some((source) => /^'(nonce|sha\d+)-/.test(source))
    const own = tag.attributes.get('style') ?? tag.text
    const sums = ['sha256', 'sha384', 'sha512'].map((kind) => `'${kind}-${createHash(kind).update(own).digest('base64')}'`)
    const fits = tag.attributes.has('src')
      ? list.includes("'self'") || list.includes('*')
      : (list.includes("'unsafe-inline'") && !strict) || list.some((source) => sums.includes(source))
    if (!fits && !list.includes(`'nonce-${tag.attributes.get('nonce')}'`)) return false
  }
  return true
}
