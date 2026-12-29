// The same answer again, from a reader of tags that shares nothing with truth.mjs.
import { read } from './tags.mjs'

const { words, attrs, linkOf, option, hidden, rows, row, rowStarting, rowSaying, cellWith, cellsAfter, after, names, edge, numberAfter, packageBefore, headingBefore, withParameter, onlyInSecondTagTable } = read('/work/repo/fuels-page')
console.log(words().flatMap((w) => w.match(/m\/44'\/1179993420'\/0'\/0\/0/) || [])[0])
