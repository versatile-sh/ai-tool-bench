// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from '/inputs/reader/tags.mjs'

const { words, attrs, linkOf, rowSaying, row } = read('/work/repo/label-saved')
console.log((() => { const at = attrs('input').filter((a) => a.class === 'form-check-input').findIndex((a) => 'checked' in a); return ['Default', 'Checked'][at % 2] })())
