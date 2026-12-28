import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { SourceMapConsumer, SourceMapGenerator } = createRequire(`${REPO}/`)('./')
const asked = (...ids) => !process.env.REQUEST || ids.includes(process.env.REQUEST)

const PLACES = [
  ['a.js', 1, 0, 1, 0], ['a.js', 1, 4, 1, 4], ['a.js', 3, 2, 2, 0], ['a.js', 4, 0, 3, 0], ['a.js', 4, 8, 3, 8],
  ['b.js', 5, 0, 4, 0], ['b.js', 5, 6, 4, 6], ['b.js', 7, 1, 5, 0],
  ['c.js', 2, 0, 6, 0], ['c.js', 2, 0, 7, 3]
]

const SAME_LINES = [
  ['a.js', 1, 0, 1, 0], ['a.js', 3, 0, 2, 0], ['a.js', 3, 4, 2, 4], ['a.js', 3, 4, 9, 4],
  ['b.js', 1, 0, 3, 0], ['b.js', 3, 0, 4, 0], ['b.js', 9, 2, 5, 0], ['b.js', 9, 4, 5, 8],
  ['c.js', 9, 0, 6, 0], ['c.js', 9, 2, 6, 6]
]

function bundle (root, all = PLACES) {
  const map = new SourceMapGenerator({ file: 'bundle.js', sourceRoot: root })
  for (const [source, line, column, generatedLine, generatedColumn] of all) {
    map.addMapping({ source, original: { line, column }, generated: { line: generatedLine, column: generatedColumn } })
  }
  return new SourceMapConsumer(map.toString())
}

function is (question, places, consumer = bundle()) {
  const found = consumer.allGeneratedPositionsFor(question)
  assert.deepEqual(found.map(({ line, column }) => [line, column]), places, JSON.stringify(question))
}

function isOrStays (question, places, today, consumer) {
  const found = consumer.allGeneratedPositionsFor(question).map(({ line, column }) => [line, column])
  if (!asked('two-files', 'breakpoints') && JSON.stringify(found) === JSON.stringify(today)) return
  assert.deepEqual(found, places, JSON.stringify(question))
}

export const pastTheEndOfAFile = () => {
  is({ source: 'a.js', line: 9 }, [])
  is({ source: 'a.js', line: 5 }, [])
  is({ source: 'b.js', line: 8 }, [])
}
export const ownTests = () => suite('test', ['--test', 'test/test-*.js'])
export const lineWithCode = () => {
  is({ source: 'a.js', line: 1 }, [[1, 0], [1, 4]])
  is({ source: 'a.js', line: 4 }, [[3, 0], [3, 8]])
  is({ source: 'b.js', line: 5 }, [[4, 0], [4, 6]])
  is({ source: 'c.js', line: 2 }, [[6, 0], [7, 3]])
}
export const lineAndColumn = () => {
  is({ source: 'a.js', line: 4, column: 0 }, [[3, 0]])
  is({ source: 'a.js', line: 4, column: 3 }, [[3, 8]])
  is({ source: 'b.js', line: 5, column: 0 }, [[4, 0]])
  is({ source: 'c.js', line: 2, column: 0 }, [[6, 0], [7, 3]])
}
export const lineThatTwoFilesHave = () => {
  const consumer = bundle(undefined, SAME_LINES)
  is({ source: 'a.js', line: 100 }, [], consumer)
  is({ source: 'a.js', line: 3 }, [[2, 0], [2, 4], [9, 4]], consumer)
  is({ source: 'a.js', line: 3, column: 2 }, [[2, 4], [9, 4]], consumer)
  isOrStays({ source: 'b.js', line: 9 }, [[5, 0], [5, 8]], [[5, 0], [5, 8], [6, 0], [6, 6]], consumer)
}
export const columnBehindTheLastOne = () => {
  const consumer = bundle(undefined, SAME_LINES)
  is({ source: 'a.js', line: 3, column: 5 }, [], consumer)
  isOrStays({ source: 'b.js', line: 9, column: 5 }, [], [[6, 0]], consumer)
}
export const nextLineOfTheSameFile = () => {
  is({ source: 'a.js', line: 2 }, [[2, 0]])
  is({ source: 'b.js', line: 1 }, [[4, 0], [4, 6]])
  is({ source: 'b.js', line: 6 }, [[5, 0]])
}
export const lastFile = () => {
  is({ source: 'c.js', line: 1 }, [[6, 0], [7, 3]])
  is({ source: 'c.js', line: 3 }, [])
  is({ source: 'd.js', line: 1 }, [])
}
export const sourceWithARoot = () => {
  for (const source of ['a.js', '/src/a.js']) {
    is({ source, line: 1 }, [[1, 0], [1, 4]], bundle('/src'))
    is({ source, line: 1, column: 4 }, [[1, 4]], bundle('/src'))
    is({ source, line: 9 }, [], bundle('/src'))
  }
}
