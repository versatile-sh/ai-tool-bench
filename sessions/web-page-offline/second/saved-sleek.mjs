// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/sleek-saved')
console.log((() => { const o = attrs('option'); return String((o.findIndex((a) => 'selected' in a) % 5) + 1) })())
