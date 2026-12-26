import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import type { Answer } from '../../../src/data/scorecard.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { suites } from '../../../src/suites.ts'
import { entries } from '../results/list.server.ts'
import { toolHead } from '../tool/data.server.ts'
import type { Advice, Leave } from './advice.ts'
import {
  digestOf,
  type Digest,
  type Jobs,
  type NamedWay,
  type Said,
  type Side,
  type Text,
} from './data.server.ts'
import { FEW } from './ends.ts'
import { stripOf } from './strip.ts'
import { Summary } from './summary.tsx'

/** Every tool is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const same = (text: string) => ({ en: text, 'pt-br': text })

const answer = (more: Partial<Answer> = {}): Answer => ({
  main: 'price',
  change: -20,
  proven: true,
  failed: false,
  lost: false,
  ...more,
})

const said = (id: string, more: Partial<Said> = {}): Said => ({
  id,
  name: same(`Test ${id}`),
  href: `/ai/invented/tests/${id}`,
  answer: answer(),
  kept: { en: 'names', 'pt-br': 'nomes' },
  ...more,
})

const way = (arm: string, share: number, more: Partial<NamedWay> = {}): NamedWay => ({
  arm,
  role: 'simpler',
  name: same(arm),
  share,
  change: share - 100,
  each: share / 100,
  right: { passed: 9, total: 10 },
  wait: 4200,
  ...more,
})

const side = (id: string, more: Partial<Side> = {}): Side => ({
  ...said(id),
  whole: true,
  waits: true,
  count: 10,
  list: [
    way('invented', 80, { role: 'tool', tone: 'good' }),
    way('Nothing installed', 100, { role: 'nothing' }),
  ],
  ...more,
})

const jobs = (id: string): Jobs => ({
  ...said(id),
  strip: stripOf([{ change: -30 }, { change: 12 }], -20)!,
  typical: -20,
  tone: 'good',
  count: 2,
  ends: [
    { name: same('first job'), change: -30 },
    { name: same('second job'), change: 12 },
  ],
})

const text = (id: string, more: Partial<Text> = {}): Text => ({
  ...said(id),
  change: -40,
  tone: 'good',
  lost: 0,
  ...more,
})

const digest = (more: Partial<Digest>): Digest => ({
  suite: 'ai',
  tool: 'invented',
  name: 'invented',
  answers: [],
  fives: [],
  sides: [],
  jobs: [],
  texts: [],
  commands: [],
  advice: {},
  ...more,
})

function html(of: Digest, page = '/'): string {
  const Page = createRoutesStub([{ path: '*', Component: () => createElement(Summary, { digest: of }) }])
  return renderToStaticMarkup(createElement(Page, { initialEntries: [page] }))
}

const read = (of: Digest, page?: string): string => toMarkdown(html(of, page), () => [])

const count = (of: string, part: string): number => of.split(part).length - 1

const withSide = (more: Partial<Side>): string =>
  read(digest({ answers: [said('one')], sides: [side('one', more)] }))

/** The colour of the dot before the advice to leave the tool. */
const dotOf = (leave: Leave): string | undefined =>
  /y-when"><li data-tone="(\w+)"/.exec(html(digest({ advice: { leave } })))?.[1]

describe('the summary of a tool', () => {
  describe('with one recording', () => {
    const one = digest({
      answers: [said('one')],
      sides: [side('one', { winner: 'invented' })],
      jobs: [jobs('one')],
    })

    test('marks the way that pays most, once', () => {
      expect(count(html(one), 'class="gauge"')).toBe(1)
      expect(read(one)).toContain('invented · pays most')
      expect(read(one)).not.toContain('No clear winner yet')
    })

    test('gives every way with its answers, its wait and the price of a job', () => {
      expect(read(one)).toContain('9 of 10 right')
      expect(read(one)).toContain('4.2 s of waiting')
      expect(read(one)).toContain('$0.800 a job')
    })

    test('says in words what the dots show', () => {
      expect(html(one)).toContain('aria-label="2 jobs by how far their price moved, typical job −20%"')
      expect(read(one)).toContain('first job')
      expect(read(one)).toContain('second job')
    })

    test('has no table and leads to the tests', () => {
      expect(html(one)).not.toContain('<table')
      expect(html(one)).toContain('href="/ai/invented/tests"')
    })
  })

  test('marks nobody without proof, and hopes for a winner only while the recording goes on', () => {
    expect(withSide({ open: true })).toContain('No clear winner yet')
    expect(withSide({})).toContain('No clear winner')
    expect(withSide({})).not.toContain('No clear winner yet')
    expect(withSide({})).not.toContain('· pays most')
  })

  test('says beside a cheaper way how many fewer came out right', () => {
    const cheap = way('A short sentence', 80, { tone: 'bad', right: { passed: 6, total: 10 }, fewer: 3 })
    const of = digest({
      answers: [said('one')],
      sides: [side('one', { list: [cheap, way('Nothing installed', 100, { role: 'nothing' })] })],
    })
    expect(read(of)).toContain('6 of 10 right')
    expect(read(of)).toContain('3 fewer right')
    expect(read(of, '/pt-br/ai/invented')).toContain('3 certas a menos')
  })

  test('names both recordings when there are two', () => {
    const two = digest({
      answers: [said('one'), said('two')],
      sides: [side('one'), side('two')],
      jobs: [jobs('one'), jobs('two')],
    })
    expect(count(read(two), '### Test one')).toBe(1)
    expect(count(read(two), '### Test two')).toBe(1)
    expect(count(read(two), 'The dotted line is nothing installed.')).toBe(1)
    expect(read(two)).toContain('/ai/invented/tests/two')
  })

  describe('with commands only', () => {
    const commands = ['a', 'b', 'c', 'd', 'e'].map((id) => text(id))
    const only = digest({ commands, texts: [] })

    test('shows the best and the worst one and leads to all of them', () => {
      expect(count(read(only), 'nothing lost')).toBe(FEW)
      expect(read(only)).toContain('the best')
      expect(read(only)).toContain('the worst')
      expect(read(only)).toContain('[All 5 commands](/ai/invented/tests.md)')
    })

    test('names no best one while all of them are on the page', () => {
      const two = read(digest({ commands: commands.slice(0, FEW) }))
      expect(two).not.toContain('the best')
      expect(two).not.toContain('[All')
    })

    test('has no block about what pays most', () => {
      expect(read(only)).not.toContain('What pays most')
    })
  })

  test('says how far a first part is', () => {
    const first = { pairs: 5, of: 10 }
    const open = answer({ proven: false, change: 2, early: first })
    const page = read(digest({ answers: [said('one', { answer: open, first })], advice: { early: first } }))
    expect(page).toContain('we decide at 10 pairs, 5 so far')
    expect(page).toContain('Too early to say: 5 of 10 pairs recorded.')
  })

  test('marks what a shorter text loses, red where it is more than a small part', () => {
    const page = html(digest({ texts: [text('one', { tone: 'bad', lost: 0.25 })] }))
    expect(page).toContain('loses 1 in 4 names')
    expect(page).not.toContain('data-tone="good"')
  })

  test('paints a shorter text yellow, not green, when anything of it is lost', () => {
    const page = html(digest({ texts: [text('one', { tone: 'good', lost: 0.05 })] }))
    expect(page).toContain('data-tone="even"')
    expect(page).not.toContain('data-tone="good"')
  })

  test('is red about leaving the tool only where a harm is proven', () => {
    expect(dotOf({ kind: 'dearer', jobs: ['read a whole folder'], change: 99 })).toBe('bad')
    expect(dotOf({ kind: 'nothing', pairs: 128 })).toBe('even')
    expect(dotOf({ kind: 'simpler', name: same('Text without tags'), better: true })).toBe('even')
  })

  test('speaks Portuguese under its address', () => {
    const advice: Advice = { use: { kind: 'text', jobs: ['count lines'], change: -36 } }
    const page = read(digest({ answers: [said('one')], sides: [side('one')], advice }), '/pt-br/ai/invented')
    expect(page).toContain('O que compensa mais')
    expect(page).toContain('Use com `wc -l`')
    expect(page).toContain('/pt-br/ai/invented/tests')
  })
})

const tools = suites.flatMap((suite) =>
  Object.keys(suite.tools).flatMap((tool) => {
    const head = toolHead(suite.id, tool)
    return head ? [{ suite: suite.id, tool, head }] : []
  }),
)

const tenth = (value: number): number => Math.round(value * 10) / 10

describe('the summary of every tool with a result', () => {
  test.each(tools)('$tool has one only when it is in the list of the tools', ({ suite, tool }) => {
    expect(digestOf(suite, tool) !== undefined).toBe(entries().some((entry) => entry.tool === tool))
  })

  const known = tools.flatMap(({ suite, tool, head }) => {
    const found = digestOf(suite, tool)
    return found ? [{ tool, head, found }] : []
  })

  test.each(known)('$tool says the numbers of its tests', ({ head, found }) => {
    for (const { id, whole, list } of found.sides) {
      const own = list.find(({ role }) => role === 'tool')
      const row = head.tests.find((one) => one.id === id)
      if (whole && own) expect(tenth(own.change)).toBe(tenth(row?.answer?.change ?? Number.NaN))
    }
  })

  test.each(known)('$tool is green or red only where that is proven', ({ head, found }) => {
    for (const { id, tone } of [...found.jobs, ...found.texts, ...found.commands]) {
      const { proven, spoiled } = head.tests.find((one) => one.id === id)?.answer ?? {}
      if (tone === 'good') expect([id, proven]).toEqual([id, true])
      if (tone === 'bad') expect([id, [proven, spoiled].includes(true)]).toEqual([id, true])
    }
  })

  test.each(known)('$tool shows no recording with withdrawn jobs', ({ head, found }) => {
    const tests = new Set(head.tests.map(({ id }) => id))
    for (const { id } of [...found.jobs, ...found.texts, ...found.commands]) {
      expect(tests.has(id)).toBe(true)
      expect(id).not.toContain('withdrawn')
    }
  })

  test.each(known)('$tool is one page without a table, in both languages', ({ found }) => {
    for (const page of ['/', '/pt-br']) {
      expect(html(found, page)).not.toContain('<table')
      expect(read(found, page)).not.toMatch(/undefined|NaN|Infinity/)
    }
  })
})
