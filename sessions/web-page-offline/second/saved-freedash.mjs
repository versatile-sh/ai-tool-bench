// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/freedash-saved')
console.log(words().join(' ').match(/Luanch Admin (Payroll.*?Friday)/)[1])
