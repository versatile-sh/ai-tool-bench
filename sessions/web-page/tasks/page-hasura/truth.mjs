// Computes the answer from the page itself, so that nobody has to trust the expected one.
import { readFileSync } from 'node:fs'

const page = readFileSync('/work/repo/hasura-page', 'utf8')
const entities = { amp: '&', lt: '<', gt: '>', quot: '"', '#39': "'", '#x27': "'", nbsp: ' ' }
const decode = (s) => s.replace(/&(amp|lt|gt|quot|#39|#x27|nbsp);/g, (_, e) => entities[e])
const plain = decode(page.replace(/<(script|style|svg)\b[\s\S]*?<\/\1>/g, ' ').replace(/<[^>]*>/g, '')).replace(/[ \t]+/g, ' ')
const one = (find, text = page) => decode(text.match(find)?.[1] ?? '')
const all = (find, text = page) => [...text.matchAll(find)].map((m) => m.slice(1).join(' '))
const attrs = (tag) => [...page.matchAll(new RegExp(`<${tag}\\b[^>]*>`, 'g'))].map((t) =>
  Object.fromEntries([...t[0].matchAll(/([a-z-]+)=(?:"([^"]*)"|'([^']*)'|([^\s>]+))/g)].map((a) => [a[1], decode(a[2] ?? a[3] ?? a[4])])))
const versionOf = (line) => plain.slice(0, plain.indexOf(line)).match(/v\d+\.\d+\.\d+/g).at(-1)

console.log(one(/cloudApiTimeLimit <- [^\n]*?(run[A-Za-z]+Limit)\s*(?:let|$)/, plain) || one(/(runGet[A-Za-z]+)/, plain))
