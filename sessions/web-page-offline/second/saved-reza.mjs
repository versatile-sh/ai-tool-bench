// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/reza-saved')
console.log(rowSaying('Example handphone 3').find((c) => c.startsWith('Rp')))
