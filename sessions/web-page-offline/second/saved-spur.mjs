// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/spur-saved')
console.log((() => { const at = attrs('input').filter((a) => a.name === 'customRadio').findIndex((a) => 'checked' in a); return words().join(' ').match(/Toggle this custom radio|Or toggle this other custom radio|This choice seems interesting|This one rather outlandish/g)[at] })())
