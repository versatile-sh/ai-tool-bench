import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { REPO, suite } from '/inputs/lib/helpers.mjs'

const { SourceMapConsumer, SourceMapGenerator } = createRequire(`${REPO}/`)('./')

const PLACES = [
  ['a.js', 1, 0, 1, 0], ['a.js', 1, 4, 1, 4], ['a.js', 3, 2, 2, 0], ['a.js', 4, 0, 3, 0], ['a.js', 4, 8, 3, 8],
  ['b.js', 5, 0, 4, 0], ['b.js', 5, 6, 4, 6], ['b.js', 7, 1, 5, 0],
  ['c.js', 2, 0, 6, 0], ['c.js', 2, 0, 7, 3]
]

function bundle (root) {
  const map = new SourceMapGenerator({ file: 'bundle.js', sourceRoot: root })
  for (const [source, line, column, generatedLine, generatedColumn] of PLACES) {
    map.addMapping({ source, original: { line, column }, generated: { line: generatedLine, column: generatedColumn } })
  }
  return new SourceMapConsumer(map.toString())
}

function is (question, places, consumer = bundle()) {
  const found = consumer.allGeneratedPositionsFor(question)
  assert.deepEqual(found.map(({ line, column }) => [line, column]), places, JSON.stringify(question))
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
  }
}
