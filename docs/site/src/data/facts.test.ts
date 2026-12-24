import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { invented } from '../machine/invented.ts'
import { trial } from '../machine/trial.ts'
import { suites } from '../suites.ts'
import { findFacts, lostIn, patternsOf, segments } from './facts.ts'
import { lostFacts } from './item.server.ts'
import { suiteData } from './store.server.ts'

const one = (pattern: string, original: string) => findFacts(original, [['', pattern]])

const commits = 'commit 2c1b30d0503c\nfile app.py:12: x\n'

describe('a fact is visible only as the instrument sees it', () => {
  test.each([
    ['the same word', String.raw`(server\.go)`, 'server.go\n', 'a server.go b', true],
    ['the end of a longer word', String.raw`(server\.go)`, 'server.go\n', 'apiserver.go', false],
    ['the start of a longer word', '(test_a)', 'test_a\n', 'test_ab', false],
    ['a piece of a longer number', String.raw`(\d+)`, '12\n', '3123', false],
    [
      'a longer word first, then the word',
      String.raw`(server\.go)`,
      'server.go\n',
      'apiserver.go server.go',
      true,
    ],
    ['a letter with an accent is a letter', '(caf)', 'caf\n', 'café', false],
    ['a sign beside the word', String.raw`(\d+)`, '12\n', '(12)', true],
    ['a fact that ends with a sign', String.raw`(run\()`, 'run(\n', 'run(x', true],
    ['a short commit id', String.raw`^commit (\w{7})`, commits, '2c1b30d050 title', true],
    ['a short commit id inside another', String.raw`^commit (\w{7})`, commits, 'ff2c1b30d050 title', false],
    ['no group means the whole match', String.raw`\w+\.py:\d+`, commits, 'app.py:12', true],
    ['another line number', String.raw`(\w+\.py:\d+)`, commits, 'app.py:123', false],
    ['seen once inside a word, so not strict there', '(ab)', 'ab\nabc\n', 'abd', true],
  ])('%s', (_, pattern, original, text, seen) => {
    const facts = one(pattern, original)
    expect(facts).toHaveLength(1)
    expect(lostIn(facts, text)).toHaveLength(seen ? 0 : 1)
  })

  test('is read line by line and counts once, with every place kept', () => {
    const facts = one(String.raw`^[+]\s*(\S+)`, '+\nhidden\n+ one\n+one\n+two\n')
    expect(facts.map((fact) => [fact.value, fact.at.length])).toEqual([
      ['one', 2],
      ['two', 1],
    ])
  })

  test('is counted apart for each kind a case names', () => {
    const patterns = patternsOf({ file: String.raw`(\w+\.py)`, line: String.raw`:(\d+)`, broken: 3 })
    const facts = findFacts('app.py:12\ncli.py:40\n', patterns)
    expect(facts.map((fact) => `${fact.kind} ${fact.value}`)).toEqual([
      'file app.py',
      'file cli.py',
      'line 12',
      'line 40',
    ])
  })

  test('marks every place of what each side lost, and only that', () => {
    const original = 'a.py b.py a.py'
    const facts = one(String.raw`\w\.py`, original)
    const lost = new Map([
      ['short', lostIn(facts, 'b.py')],
      ['none', lostIn(facts, '')],
    ])
    expect(segments(original, lost).map((piece) => [piece.text, piece.lost?.join(' ')])).toEqual([
      ['a.py', 'short none'],
      [' ', undefined],
      ['b.py', 'none'],
      [' ', undefined],
      ['a.py', 'short none'],
    ])
  })
})

const published = suites.flatMap((suite) => {
  const { cases, facts } = suiteData(suite)
  return cases.flatMap((entry) =>
    entry.items
      .filter((item) => item.facts && facts.get(entry.id)?.has(item.id))
      .filter((item) => Object.keys(item.texts).length > 0)
      .map((item) => ({ suite, entry, item })),
  )
})

describe('the marks on the published texts', () => {
  const sides = published.flatMap(({ suite, entry, item }) => {
    const base = entry.arms.find((arm) => arm.role === 'baseline')?.name
    const lost = lostFacts(suite.id, entry.tool, entry.id, item.slug)
    const shown = (arm: string) => !item.texts[arm]?.some((ref) => ref.withheld)
    return Object.keys(item.texts)
      .filter((arm) => arm !== base && shown(arm) && shown(base ?? arm))
      .map((arm) => ({ name: `${entry.id}/${item.id}/${arm}`, item, arm, gone: lost?.get(arm) }))
  })

  test('are there for every side of every example', () => {
    expect(sides.filter(({ gone }) => !gone).map(({ name }) => name)).toEqual([])
  })

  test('are, kind by kind, as many as the published result says were lost', () => {
    const wrong = sides.flatMap(({ name, item, arm, gone = [] }) =>
      Object.entries(item.facts?.kinds ?? { '': item.facts! }).flatMap(([kind, counted]) => {
        const marked = gone.filter((fact) => fact.kind === kind).length
        const stated = counted.wanted - (counted.arms[arm] ?? Number.NaN)
        return marked === stated ? [] : [`${name} ${kind}: ${marked} marked, ${stated} lost`]
      }),
    )
    expect(wrong).toEqual([])
  })
})

describe('the marks on the texts of an invented test', () => {
  const { begin, end } = trial(
    invented({
      id: 'rtk-commands',
      names: ['search'],
      wanted: [3],
      facts: String.raw`^([\w/]+\.py:\d+)`,
      sides: [
        {
          name: 'raw',
          role: 'baseline',
          values: [30],
          texts: ['app.py:12: one\napp.py:40: two\ncli.py:7: three\n'],
        },
        { name: 'rtk', role: 'candidate', values: [10], kept: [1], texts: ['app.py:12: one\n2 more\n'] },
      ],
    }),
  )
  beforeAll(begin)
  afterAll(end)

  test('stand on what the side with the tool no longer shows', () => {
    const [suite] = suites
    const gone = lostFacts(suite?.id, 'rtk', 'rtk-commands', 'search')?.get('rtk')
    expect(gone?.map(({ value }) => value)).toEqual(['app.py:40', 'cli.py:7'])
  })
})
