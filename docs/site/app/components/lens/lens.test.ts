import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { evalList } from '../../../src/data/evals.server.ts'
import { invented } from '../../../src/machine/invented.ts'
import { trial } from '../../../src/machine/trial.ts'
import { LOST, piecesOf, type Painted } from '../../figures/painted.ts'
import { lensExample, type LensExample } from './data.server.ts'
import { Lens } from './lens.tsx'
import { align, factsOf, visible } from './text.ts'

const PLACES = '(?P<place>[\\w.]+\\.py:\\d+)'

describe('factsOf', () => {
  test('counts each value once, line by line', () => {
    const facts = factsOf(PLACES, 'a.py:1 failed\nsee a.py:1\nthen b.py:2')
    expect(facts.map(({ text, line }) => [text, line])).toEqual([
      ['a.py:1', 0],
      ['b.py:2', 2],
    ])
  })

  test('does not take a whole word for the start of a longer one', () => {
    const [fact] = factsOf('def (\\w+)', 'def add')
    expect(visible(fact!, 'add(x)')).toBe(true)
    expect(visible(fact!, 'add_header(x)')).toBe(false)
  })
})

describe('align', () => {
  test('keeps every line of both texts in order', () => {
    const places = align(['one', 'two', 'three', 'four'], ['summary', 'three'])
    expect(places.flatMap(({ was }) => (was === undefined ? [] : [was]))).toEqual([0, 1, 2, 3])
    expect(places.flatMap(({ now }) => (now === undefined ? [] : [now]))).toEqual([0, 1])
    expect(places.find(({ now }) => now === 1)?.was).toBe(2)
  })
})

const plain = (painted: Painted): string =>
  piecesOf(painted)
    .map(({ text }) => text)
    .join('')

const marked = (painted: Painted | undefined): boolean =>
  painted ? piecesOf(painted).some(({ kind }) => kind === LOST) : false

const published = evalList().flatMap(({ tool, id }) => {
  const example = lensExample({ tool, test: id })
  return example ? [{ test: id, example }] : []
})

const lostIn = ({ rows }: LensExample): number =>
  rows.reduce((sum, row) => sum + row.facts[0] - row.facts[1], 0)

describe('lensExample', () => {
  test('has nothing to show for a test that is not there', () => {
    expect(lensExample({ tool: 'rtk', test: 'no-such-test' })).toBeUndefined()
  })

  test.each(published)('$test: the rows add up to the whole texts', ({ example }) => {
    const side = (index: 0 | 1) => example.rows.reduce((sum, row) => sum + row.chars[index], 0)
    expect([side(0), side(1)]).toEqual(example.characters)
  })

  test.each(published)('$test: the facts shown are the facts the instrument stored', ({ example }) => {
    const { list, wanted, kept } = example.facts ?? { list: [], wanted: 0, kept: 0 }
    expect(list).toHaveLength(wanted)
    expect(lostIn(example)).toBe(wanted - kept)
  })

  test.each(published)('$test: a row with nothing left of it says why', ({ example }) => {
    expect(example.rows.every((row) => (row.now ? row.cut === undefined : row.cut !== undefined))).toBe(true)
  })

  describe('with an invented report of a failed test', () => {
    const { begin, end } = trial(
      invented({
        id: 'rtk-test-output',
        wanted: [2],
        facts: PLACES,
        sides: [
          {
            name: 'raw',
            role: 'baseline',
            values: [40],
            texts: ['assert {"a": 1} == {"a": 2}\napp.py:12 in one\nthe end of it all\ncli.py:40 in two\n'],
          },
          {
            name: 'rtk',
            role: 'candidate',
            values: [20],
            kept: [1],
            texts: ['app.py:12 in one\n1 failed: assert {"a": 1} == {"a": 2}\n'],
          },
        ],
      }),
    )
    beforeAll(begin)
    afterAll(end)

    test('marks the lost fact and calls a line that moved not lost', () => {
      const example = lensExample({ tool: 'rtk', test: 'rtk-test-output' })
      const rowOf = (start: string) =>
        example?.rows.find((row) => row.was && plain(row.was).startsWith(start))
      expect(example?.facts?.list.filter(({ lost }) => lost).map(({ text }) => text)).toEqual(['cli.py:40'])
      expect(example && lostIn(example)).toBe(1)
      expect(['assert', 'app.py', 'cli.py'].map((start) => rowOf(start)?.cut)).toEqual([
        'moved',
        undefined,
        'gone',
      ])
      expect(['app.py', 'cli.py'].map((start) => marked(rowOf(start)?.was))).toEqual([false, true])
    })
  })
})

const drawn = (example: LensExample): string =>
  renderToStaticMarkup(createElement(MemoryRouter, null, createElement(Lens, { example })))

describe('the colour of what is no longer read', () => {
  test.each(published)('$test: amber where facts are gone, green only where all are kept', ({ example }) => {
    const html = drawn(example)
    const doubted = lostIn(example) > 0
    expect(/<p class="la-gone"[^>]* data-doubt="true"/.test(html)).toBe(doubted)
    expect(/<span class="la-bar"[^>]* data-doubt="true"/.test(html)).toBe(doubted)
  })
})
