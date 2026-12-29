// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from './tags.mjs'

const { words, attrs, linkOf, option, hidden, rows, row, rowStarting, rowSaying, cellWith, cellsAfter, after, names, edge, numberAfter, packageBefore, headingBefore, withParameter, onlyInSecondTagTable } = read('/work/repo/authelia-page')
console.log(attrs('input').find((a) => a.id === 'search-input').placeholder)
