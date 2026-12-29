// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/sneat-saved')
console.log(attrs('a').find((a) => (a.href || '').includes('/discussions/')).href)
