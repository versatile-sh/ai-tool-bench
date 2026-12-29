// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/robust-saved')
console.log(words().join(' ').match(/5 New (Invoice 8821 was rejected)/)?.[1] ?? words().join(' ').match(/(Invoice 8821 was rejected)/)[1])
