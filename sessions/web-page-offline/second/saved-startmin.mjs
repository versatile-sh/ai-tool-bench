// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/startmin-saved')
console.log(attrs('input').find((a) => (a.placeholder || '').startsWith('Cost')).placeholder)
