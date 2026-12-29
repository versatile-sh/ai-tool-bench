// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/metis-saved')
console.log(words().join(' ').match(/New user registered.*?(Nightly.*?failed)/)[1])
