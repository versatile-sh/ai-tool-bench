// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/adminlte-saved')
console.log(attrs('input').find((a) => a.id === 'profile-role').value)
