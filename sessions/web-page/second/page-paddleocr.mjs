// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from './tags.mjs'

const { words, attrs, linkOf, option, hidden, rows, row, rowStarting, rowSaying, cellWith, cellsAfter, after, names, edge, numberAfter, packageBefore, headingBefore, withParameter, onlyInSecondTagTable } = read('/work/repo/paddleocr-page')
console.log(attrs('a').find((a) => a.title === 'Edit this page').href.split('/edit/main/')[1])
