import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createElement, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { PROGRAM_ID, PROGRAM_PAGE } from '../../../src/data/program.ts'
import type { Choice } from '../../../src/data/choices.ts'
import { choiceTable } from '../../../src/data/choices.server.ts'
import { CALLS as KNOWN, TABLE as COPY, type Call } from '../../../src/data/select-calls.server.ts'
import { WHYS } from '../../../src/data/select-names.ts'
import type { Source, Standing } from '../../../src/data/select.ts'
import type { Words } from '../../../src/data/status.ts'
import { choice, REASONS, tableOf, way } from '../../../src/machine/invented-best.ts'
import { invented } from '../../../src/machine/invented.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { trial } from '../../../src/machine/trial.ts'
import { choiceRows, type Dearer, type Row } from '../best/data.server.ts'
import { Calls } from './calls.tsx'
import { casesOf } from './cases.ts'
import { Demo } from './demo.tsx'
import type { Beyond } from './beyond.server.ts'
import { renewed, select, selectOf, type CallRow, type Select } from './data.server.ts'
import { calledOf, verdictsOf } from './verdicts.server.ts'
import { Verdicts } from './verdicts.tsx'
import { Hero } from './hero.tsx'
import { Install } from './install.tsx'
import { PartsCard } from './parts-card.tsx'
import { ASKED, Questions } from './questions.tsx'
import { callOf } from './tool-call.server.ts'
import {
  BETWEEN,
  CARD,
  CLAIM,
  CODE,
  countsSaid,
  NEXT,
  NOT_PUBLIC,
  OWN_TEST_AT,
  PARTS,
  partPath,
  REPEAT_AT,
  saidOf,
  toneFor,
  WHAT,
  type Counts,
} from './words.ts'

const same = (name: string): Words => ({ en: name, 'pt-br': name })

const BOTH = [
  ['', 'en'],
  ['/pt-br', 'pt-br'],
] as const

const TABLE = tableOf(
  [
    choice('esbuild-minify', 'read a JavaScript file', 'minify', 'esbuild', {
      reason: 'proven',
      state: 'on',
    }),
    choice('toon-json', 'read a JSON file', 'jq-compact', 'jq', { change_pct: -16 }),
    choice('toon-json', 'read a JSON file', 'toon', 'toon', { reason: 'simpler-way', behind: 'jq-compact' }),
    choice('rtk-wc', 'count lines', 'rtk', 'rtk', { change_pct: -36 }),
    choice('rtk-grep', 'search in files', 'rtk', 'rtk', { reason: 'no-saving', change_pct: -15 }),
    choice('html-to-markdown', 'read a web page', 'html2markdown', 'html-to-markdown', {
      reason: 'named-loss',
      state: 'named_loss',
      loss: { words: 'titles', parts: [{ kind: 'titles', lost: 4, of: 48 }] },
      saving: { test: 'work-pages', change_pct: -42, examples: 11 },
    }),
    choice('ast-grep-outline', 'see what a Python file holds', 'outline', 'ast-grep', {
      reason: 'no-quality',
      why: 'The output is smaller, but something is lost.',
    }),
  ],
  [
    way('rtk-wc', 'count lines', 'expert-flags', 'wc -l < file', { change_pct: -28 }),
    way('rtk-grep', 'search in files', 'expert-flags', 'git grep -n --heading', { change_pct: -34 }),
  ],
  [
    choice('work-toon', 'read a JSON file, pasted', 'compact-json', 'jq', { reason: 'proven', state: 'on' }),
    choice('work-toon', 'read a JSON file, pasted', 'toon', 'toon', {
      reason: 'simpler-way',
      behind: 'compact-json',
    }),
    choice('work-pages', 'read a web page, pasted', 'markdown', 'html-to-markdown', {
      reason: 'named-loss',
      state: 'named_loss',
      loss: { words: 'titles', parts: [{ kind: 'titles', lost: 4, of: 48 }] },
      saving: { test: 'work-pages', change_pct: -42, examples: 11 },
    }),
  ],
)

const SAID = new Map(Object.values(WHYS).map(({ reason, said, no }) => [reason, { said, no }]))

/** Where a call stands and why, as the table of our program says it. */
type Told = Pick<Call, 'standing' | 'reason'>
const ON: Told = { standing: 'on', reason: 'proven' }
const ASKS: Told = { standing: 'asks', reason: 'named-loss' }
const WAITS: Told = { standing: 'waits', reason: 'candidate' }
const off = (reason: string): Told => ({ standing: 'off', reason })

const call = (id: string, told: Told, more: Partial<Call> = {}): Call => ({
  id,
  name: { en: `the call ${id.replace('.', ' ')}`, 'pt-br': `a chamada ${id.replace('.', ' ')}` },
  counted: told.standing !== 'off',
  ...(SAID.get(told.reason) ?? { said: same(told.reason) }),
  ...told,
  ...more,
})

const file = (id: string, ending: string, by: string, side: string, told: Told): Call =>
  call(id, told, { tool: id.split('.')[0], typed: 'cat', ending, test: by, side })

/** Calls as the table of our own program has them; four of them have no result here. */
const CALLS: Call[] = [
  call('jq.pasted', ON, {
    tool: 'jq',
    pasted: true,
    test: 'work-toon',
    side: 'compact-json',
    right: { test: 'work-toon', with: 129, without: 130, of: 130 },
  }),
  file('esbuild.js', '.js', 'esbuild-minify', 'minify', ON),
  file('html-to-markdown.page', '.html', 'html-to-markdown', 'html2markdown', ASKS),
  call('html-to-markdown.pasted', ASKS, {
    tool: 'html-to-markdown',
    pasted: true,
    test: 'work-pages',
    side: 'markdown',
  }),
  file('jq.json', '.json', 'toon-json', 'jq-compact', WAITS),
  call('grep-short.tree', WAITS, {
    ours: true,
    plain: 'git grep -n --heading',
    typed: 'grep -rn',
    test: 'rtk-grep',
    side: 'expert-flags',
  }),
  call('rtk.wc', WAITS, { tool: 'rtk', typed: 'wc -l', test: 'rtk-wc', side: 'rtk' }),
  call(
    'ast-grep.question',
    { standing: 'waits', reason: 'own-way' },
    { tool: 'ast-grep', test: 'ast-grep-outline', side: 'outline', kind: 'who calls it', counted: false },
  ),
  file('ast-grep.outline', '.py', 'ast-grep-outline', 'outline', off('no-quality')),
  file('toon.json', '.json', 'toon-json', 'toon', off('simpler-way')),
  call('toon.pasted', off('simpler-way'), { tool: 'toon', pasted: true, test: 'work-toon', side: 'toon' }),
  call('rtk.grep', off('no-saving'), { tool: 'rtk', typed: 'grep', test: 'rtk-grep', side: 'rtk' }),
  call('wc-short.lines', off('taken'), {
    ours: true,
    plain: 'wc -l < file',
    typed: 'wc -l',
    test: 'rtk-wc',
    side: 'expert-flags',
  }),
  call('rtk.git-branch', off('no-test'), {
    tool: 'rtk',
    typed: 'git branch -a',
    test: 'rtk-git-branch',
    side: 'rtk',
  }),
  call('caveman.caveman', off('no-saving'), {
    tool: 'caveman',
    right: { test: 'agent-sessions', with: 129, without: 137, of: 141 },
  }),
  call('caveman.ultracave', off('no-test'), { tool: 'caveman' }),
]

const drawn = (page: string, part: ReactElement): string =>
  renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, part))
const read = (page: string, part: ReactElement): string =>
  toMarkdown(`<main>${drawn(page, part)}</main>`, () => [])

const { begin, end } = trial({
  ...invented({
    id: 'esbuild-minify',
    wanted: [30, 30],
    sides: [
      { name: 'raw', role: 'baseline', values: [1000, 1000] },
      { name: 'minify', role: 'candidate', values: [600, 600] },
    ],
  }),
  'results/best.json': JSON.stringify(TABLE),
})
let rows = new Map<string, Row>()
let found: Select

beforeAll(() => {
  begin()
  rows = choiceRows()
  found = {
    ...selectOf(CALLS, rows),
    questions: REASONS.length - 2,
    most: 2,
    tableAt: 'https://example.com/table',
  }
})
afterAll(end)

const idsOf = (standing: Standing): string[] =>
  found.rows.filter((row) => row.standing === standing).map(({ id }) => id)
const rowOf = (id: string) => found.rows.find((row) => row.id === id)

describe('what our own tool does with a call today', () => {
  test('is decided by its own table alone, and what came furthest stands first', () => {
    expect(found.counts).toEqual({ all: 16, on: 2, asks: 2, waits: 4, off: 8 })
    expect(idsOf('on')).toEqual(['jq.pasted', 'esbuild.js'])
    expect(idsOf('asks')).toEqual(['html-to-markdown.pasted', 'html-to-markdown.page'])
    expect(idsOf('waits').toSorted()).toEqual(['ast-grep.question', 'grep-short.tree', 'jq.json', 'rtk.wc'])
    const { counts, examples, rows: all } = selectOf(CALLS, new Map())
    expect(counts).toEqual(found.counts)
    expect([examples, all.filter(({ brief }) => brief)]).toEqual([[], []])
  })

  test('has the reason of that table, and says so where nothing was tested', () => {
    expect(rowOf('rtk.git-branch')).toMatchObject({
      no: { en: 'No test yet' },
      why: { en: 'There is no test yet.' },
      test: undefined,
    })
    expect(rowOf('rtk.grep')?.no.en).toBe('No proven saving')
    expect(rowOf('wc-short.lines')?.no.en).toBe('Another way is on for this command')
    expect(rowOf('wc-short.lines')?.why.en).toMatch(
      /^Another way is on for the same command\. 28% less to read/,
    )
  })

  test('names a price where whole jobs decided, and text to read everywhere else', () => {
    expect(rowOf('html-to-markdown.page')?.brief).toMatchObject({
      number: { en: '42%' },
      of: { en: 'cheaper' },
    })
    expect(rowOf('rtk.wc')?.brief).toMatchObject({ number: { en: '36%' }, of: { en: 'less to read' } })
  })

  test('names no number of a call that was measured in another way, only what the whole test found', () => {
    const { brief, why, no } = rowOf('ast-grep.question') ?? {}
    expect(brief).toBeUndefined()
    expect(no?.en).toBe('Won in our test, not proven that Claude asks at the right time')
    expect(why?.en).toMatch(
      /^It won in our test, but it is not proven yet that Claude asks it at the right time; that test comes now\. The whole test: /,
    )
  })
})

const kind = (name: string, on: boolean) => ({ name, on, examples: 15, items: 30, better: 29 })

const asked = (from: string, more: Partial<Choice>): Choice => ({
  test: from,
  side: 'ours',
  ours: true,
  tool: 'ast-grep',
  version: '1',
  against: 'no-tool',
  reason: 'proven',
  why: '',
  examples: 15,
  on: true,
  right: { test: from, with: 109, without: 96, of: 120 },
  parts: [kind('who calls it', true)],
  ...more,
})

describe('a call after a newer test of our own program', () => {
  const waits = CALLS.find(({ id }) => id === 'ast-grep.question')
  if (!waits) throw new Error('no call that waits')

  test('is on from the next version, with the numbers of that test, as soon as the benchmark has it', () => {
    expect(renewed(waits, [])).toBe(waits)
    expect(renewed(waits, [asked('new', { ours: undefined })])).toBe(waits)
    const now = renewed(waits, [asked('new', {})])
    expect(now).toMatchObject({ standing: 'on', next: true, reason: 'proven', test: 'new', side: 'ours' })
    expect(now.right).toEqual({ test: 'new', with: 109, without: 96, of: 120 })
  })

  test('is off where that test proves no saving, for all of it or for this kind alone', () => {
    const none = renewed(waits, [asked('new', { on: false, reason: 'no-saving' })])
    expect(none).toMatchObject({ standing: 'off', next: false, reason: 'no-saving' })
    const other = renewed(waits, [asked('new', { parts: [kind('who calls it', false)] })])
    expect(other).toMatchObject({ standing: 'off', reason: 'no-saving' })
  })

  test('is what the table says once the table comes from that test', () => {
    const own = Object.assign({}, waits, { test: 'new' }, ON)
    expect(renewed(own, [asked('new', {})])).toBe(own)
  })
})

const start = (side: string, more: Partial<Choice>): Choice =>
  asked('small-start', {
    side,
    tool: '',
    plain: 'claude with less',
    on: false,
    reason: 'ours-waits',
    parts: [],
    ...more,
  })
const untested = (side: string): Call => call(`claude-short.${side}`, off('no-test'), { ours: true })

describe('a start of Claude Code that the program calls untested', () => {
  test('waits for a second recording, or is left to the person, and is neither proven nor refused', () => {
    const later = renewed(untested('gentle'), [start('gentle', { waits: 'second recording' })])
    expect(later).toMatchObject({ standing: 'waits', no: { en: 'Waits for a second recording' } })
    const yours = renewed(untested('four-tools'), [start('four-tools', { waits: 'person' })])
    expect(yours).toMatchObject({ standing: 'off', no: { en: 'Your choice', 'pt-br': 'Você decide' } })
  })

  test('is off for the reason of the rule where the test speaks against it', () => {
    const less = renewed(untested('gentle'), [
      start('gentle', { waits: 'second recording', reason: 'ours-fewer-right' }),
    ])
    expect(less).toMatchObject({ standing: 'off', reason: 'ours-fewer-right', test: 'small-start' })
    expect(less.no).toBeUndefined()
  })

  test('is never on by a test alone, and stays as it is without one', () => {
    const own = untested('gentle')
    expect(renewed(own, [start('gentle', { on: true, reason: 'proven' })])).toBe(own)
    expect(renewed(own, [])).toBe(own)
  })
})

describe('what it calls, asks about and never calls', () => {
  const dearer: Dearer[] = [
    {
      tool: 'a',
      name: 'A',
      job: same('Ask'),
      change: 21,
      right: { test: 't', with: 98, without: 96, of: 120 },
    },
    { tool: 'b', name: 'B', job: same('Ask'), change: 27, test: { name: same('T'), href: '/ai/b/tests/t' } },
  ]
  const memory: Beyond = {
    id: 'memory',
    job: same('Remember'),
    use: same('Its own memory'),
    won: { tone: 'even', text: same('nothing better') },
    tested: same('a memory'),
    lost: { tone: 'even', text: same('not proven') },
    said: [same('20 of 20 against 15 of 20.')],
  }

  test('puts each call in one place, what costs most first, and says nothing of what waits', () => {
    const { on, asks, never } = verdictsOf(found, dearer, [memory])
    expect(on.map(({ id }) => id)).toHaveLength(2)
    expect(asks.every(({ tone }) => tone === 'even')).toBe(true)
    expect(never.map(({ name }) => name.en)).toEqual(['B', 'A', 'the call ast-grep outline', 'a memory'])
    expect(never[0]?.badge).toEqual({ en: '27% more expensive', 'pt-br': '27% mais caro' })
  })

  test('says two questions to one map in one line, with the number of the whole test', () => {
    const [first] = found.rows
    if (!first) throw new Error('no row')
    const question = (id: string, name: string): CallRow =>
      Object.assign({}, first, {
        id,
        name: same(name),
        kind: id,
        standing: 'on' as const,
        brief: { number: same('14%'), of: same('cheaper') },
      })
    const [one, ...more] = calledOf(
      [question('x', 'Map for "this?"'), question('y', 'Map for "that?"')],
      'on',
    )
    expect(more).toEqual([])
    expect(one).toMatchObject({ name: { en: 'Map for "this?" and "that?"' }, badge: { en: '14% cheaper' } })
  })

  test('shows each with its result and its test, in both languages, and the jobs that were right', () => {
    const of = verdictsOf(found, dearer, [memory])
    for (const [prefix] of BOTH) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Verdicts, { of, all: CALLS.length }))
      expect(html.match(/class="vd-line"/g)).toHaveLength([of.on, of.asks, of.never].flat().length)
      expect(html).toContain(`href="${prefix}/ai/b/tests/t"`)
      expect(html).toContain('98')
      expect(html).not.toMatch(/<details[^>]* open/)
    }
  })
})

describe('the number of a call on this site', () => {
  test('is the one of the table, while both come from the same results', () => {
    end()
    const [today, from] = [select(), choiceTable()?.from]
    begin()
    const measured = new Map(
      COPY.today.states.flatMap(({ entries }) => entries.map((one) => [one.id, one.measured])),
    )
    if (!today || from !== COPY.today.from) return
    for (const { id, change, brief, second } of today.rows) {
      if (second) continue
      const said = measured.get(id)
      if (said && brief)
        expect([id, said]).toEqual([id, expect.stringContaining(`${Math.round(Math.abs(change))}%`)])
    }
  }, 240_000)
})

describe('the picture', () => {
  test('starts with a command that is on, then with the one that has most ways without a loss', () => {
    expect(found.examples.map(({ typed }) => typed.en)).toEqual([
      'cat file.js',
      'wc -l',
      'grep',
      'cat file.json',
      'cat file.html',
      'cat file.py',
    ])
    const none = CALLS.map((one) => (one.standing === 'on' ? Object.assign({}, one, off('luck')) : one))
    expect(selectOf(none, rows).examples[0]?.typed.en).toBe('wc -l')
  })

  test('tells no story twice', () => {
    const lost = rows.get('ast-grep-outline outline')
    if (!lost) throw new Error('no row that loses something')
    const more = new Map(rows).set('again x', { ...lost, choice: { ...lost.choice, job: 'find files' } })
    const again = call('again.x', off('no-quality'), {
      tool: 'ast-grep',
      typed: 'find',
      test: 'again',
      side: 'x',
    })
    const { counts, examples } = selectOf([...CALLS, again], more)
    expect(counts.off).toBe(found.counts.off + 1)
    expect(examples.map(({ id }) => id)).toEqual(found.examples.map(({ id }) => id))
  })

  test('opens with what is on, then takes the commands and what a person pastes, each once', () => {
    const cases = casesOf(found)
    expect(cases.map(({ id, pasted, row }) => [pasted, id, row.standing, row.to.en])).toEqual([
      [false, 'read a JavaScript file', 'on', 'esbuild'],
      [true, 'pasted JSON', 'on', 'jq'],
      [false, 'count lines', 'waits', 'rtk'],
      [false, 'search in files', 'off', 'rtk'],
      [false, 'read a JSON file', 'waits', 'jq'],
      [true, 'pasted web page', 'asks', 'html-to-markdown'],
    ])
  })

  test('says for each choice who gets it, what is left, what is lost and what is decided', () => {
    const text = read(PROGRAM_PAGE, createElement(Demo, found))
    expect(text).toMatch(/You paste \**Web page/)
    for (const words of [
      'shortens the text',
      'only with your yes',
      'stays out',
      'Loses 4 of 48 titles',
      '58%',
    ])
      expect(text).toContain(words)
  })

  test('says what is lost in one short line, and that nobody counted it where nobody did', () => {
    expect(rowOf('esbuild.js')?.loses).toEqual({ en: 'nothing is lost', 'pt-br': 'nada se perde' })
    expect(rowOf('html-to-markdown.page')?.loses).toEqual({
      en: 'loses 4 of 48 titles',
      'pt-br': 'perde 4 de 48 títulos',
    })
    expect(rowOf('rtk.wc')?.loses).toBeUndefined()
    expect(read(PROGRAM_PAGE, createElement(Demo, found))).toContain('Nobody counted the loss')
  })

  test('joins the leaves only where a tool is on, works without a script, and needs a result', () => {
    const html = drawn(PROGRAM_PAGE, createElement(Demo, found))
    expect(html.match(/type="radio"/g)).toHaveLength(6)
    expect(html.match(/checked=""/g)).toHaveLength(1)
    expect(html.match(/class="ren-case"/g)).toHaveLength(6)
    expect(html.match(/data-joined/g)).toHaveLength(
      casesOf(found).filter(({ row }) => row.standing === 'on').length,
    )
    expect(drawn(PROGRAM_PAGE, createElement(Demo, { examples: [], pasted: [] }))).toBe('')
  })

  test('has one colour for a decision: red only where the work gets worse', () => {
    expect(toneFor('on', 'good')).toBe('good')
    expect(toneFor('asks', 'good')).toBe('even')
    expect(toneFor('off', 'bad')).toBe('bad')
    expect(toneFor('off', 'good')).toBe('even')
    expect(toneFor('off', 'none')).toBe('none')
  })
})

describe('the counts of today', () => {
  const today: Counts = { all: 32, on: 0, asks: 2, waits: 9, off: 21 }

  test('keep one order, name what is on also when that is nothing, and leave out any other zero', () => {
    expect(saidOf(today)).toEqual(['on', 'asks', 'waits', 'off'])
    expect(saidOf({ ...today, asks: 0, off: 0 })).toEqual(['on', 'waits'])
  })

  test('are right for one and for many, in both languages', () => {
    expect(countsSaid('en', today)).toBe('0 on, 2 ask you first, 9 wait for a last proof, 21 off')
    expect(countsSaid('pt-br', today)).toBe(
      '0 ligadas, 2 perguntam antes, 9 esperam a última prova, 21 desligadas',
    )
    const single = { all: 4, on: 1, asks: 1, waits: 1, off: 1 }
    expect(countsSaid('en', single)).toBe('1 on, 1 asks you first, 1 waits for a last proof, 1 off')
    expect(countsSaid('pt-br', single)).toBe(
      '1 ligada, 1 pergunta antes, 1 espera a última prova, 1 desligada',
    )
  })
})

describe('the way from one to the other', () => {
  test('stands among the questions, in both languages', () => {
    const [english, portuguese] = BOTH.map(([prefix]) =>
      read(`${prefix}${PROGRAM_PAGE}`, createElement(Questions)),
    )
    expect(english).toContain('Is your tool missing?')
    expect(english).toContain(`[Test it with the same bench](${OWN_TEST_AT}).`)
    expect(portuguese).toContain(`](${OWN_TEST_AT}).`)
  })

  test('leads to places that our README has', () => {
    const readme = readFileSync(join(import.meta.dir, '../../../../../README.md'), 'utf8')
    for (const at of [OWN_TEST_AT, REPEAT_AT])
      expect(readme).toMatch(new RegExp(`id="${new URL(at).hash.slice(1)}"`))
  })
})

describe('the list', () => {
  test('names every call once, with its number, its test and its decision, what is on first', () => {
    for (const [prefix, language] of BOTH) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Calls, found))
      for (const { name, id } of CALLS) {
        const said = name[language]
        const shown = said.charAt(0).toUpperCase() + said.slice(1)
        expect([id, html.split(`<b>${shown}</b>`).length - 1]).toEqual([id, 1])
        expect(html).not.toContain(id)
      }
    }
    const text = read(PROGRAM_PAGE, createElement(Calls, found)).replaceAll('**', '')
    expect(text).toMatch(/The call rtk wc [^]*?36% less to read[^]*?Waits for a proof/)
    expect(text).toMatch(/The call html-to-markdown pasted [^]*?something gets lost[^]*?Asks you first/)
    expect(text.indexOf('The call esbuild js')).toBeLessThan(text.indexOf('The call rtk wc'))
    expect(text).toContain('](/ai/esbuild/tests/esbuild-minify.md)')
    expect(text).toContain('All shorter ways without a loss take at most 2.0% off the price of a usual job.')
  })

  test('shows at first only what is on, with what it saves; every other call is one click away', () => {
    const html = drawn(PROGRAM_PAGE, createElement(Calls, found))
    expect(html).not.toMatch(/<details[^>]* open/)
    const [first = '', others = ''] = html.split('The other 14, and why not')
    expect(first.match(/class="ren-call"/g)).toHaveLength(found.counts.on)
    expect(first).toMatch(/The call esbuild js<[^]*Nothing is lost<[^]*40% less to read/)
    expect(others.match(/class="ren-call"/g)).toHaveLength(CALLS.length - found.counts.on)
    expect(others).toMatch(/All <small>14<\/small>[^]*Waits <small>4<\/small>/)
  })

  test('says so while nothing is on', () => {
    const none = selectOf(
      CALLS.filter(({ standing }) => standing !== 'on'),
      rows,
    )
    const [english, portuguese] = BOTH.map(([prefix]) =>
      read(`${prefix}${PROGRAM_PAGE}`, createElement(Calls, Object.assign({}, found, none))),
    )
    expect(english).toContain('Nothing is on yet.')
    expect(english).toContain('All 14, and why not')
    expect(portuguese).toContain('Nada está ligado ainda.')
  })

  test('says which ways are our own, and never that of a tool', () => {
    const [english = '', portuguese = ''] = BOTH.map(([prefix]) =>
      drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Calls, found)),
    )
    expect(english).toContain('The call grep-short tree</b><small> ours</small>')
    expect(portuguese).toContain('A chamada grep-short tree</b><small> nosso</small>')
    expect(english.match(/> ours</g)).toHaveLength(CALLS.filter(({ ours }) => ours).length)
  })

  test('is sorted by what a person is doing as soon as the table says it, in its order', () => {
    const kinds: Record<string, Words> = {
      pasted: { en: 'What you paste', 'pt-br': 'O que você cola' },
      page: { en: 'Web page', 'pt-br': 'Página da web' },
    }
    const sorted = CALLS.map((one) =>
      Object.assign({}, one, {
        category: kinds[one.id.split('.')[1] ?? ''] ?? { en: 'Command output', 'pt-br': 'Saída de comandos' },
      }),
    )
    const grouped = Object.assign({}, found, selectOf(sorted, rows))
    const html = drawn(`/pt-br${PROGRAM_PAGE}`, createElement(Calls, grouped))
    const names = [...html.matchAll(/class="ren-kind">([^<]+)</g)].map(([, name]) => name)
    expect(names).toEqual(['O que você cola', 'Saída de comandos', 'Página da web'])
    expect(found.kinds).toEqual([])
    expect(html).not.toMatch(/<details[^>]* open/)
    expect(html.match(/class="ren-call"/g)).toHaveLength(CALLS.length)
    const [, pasted = ''] = html.split('O que você cola')
    const many = sorted.filter(
      ({ category, standing }) => category.en === 'What you paste' && standing !== 'on',
    ).length
    expect(pasted.slice(0, 400)).toMatch(new RegExp(`>${many} chamadas<[^]*>1 pergunta antes<`))
  })

  test('says how many whole jobs were right with a call and without it, always both', () => {
    const [english = '', portuguese = ''] = BOTH.map(([prefix]) =>
      read(`${prefix}${PROGRAM_PAGE}`, createElement(Calls, found)),
    )
    expect(english).toContain(
      'Whole jobs that came out right: 129 of 130 with it, 130 of 130 without it. So small a difference may be luck.',
    )
    expect(portuguese).toContain('Tarefas inteiras certas: 129 de 141 com, 137 de 141 sem.')
    expect(english.match(/may be luck/g)).toHaveLength(1)
    expect(english.match(/came out right/g)).toHaveLength(2)
  })

  test('says the day of the newest recording where the table has it', () => {
    const recorded: Words = { en: '24 December 2026', 'pt-br': '24/12/2026' }
    const page = `/pt-br${PROGRAM_PAGE}`
    expect(read(page, createElement(Calls, { ...found, recorded }))).toContain(
      'com gravações até 24/12/2026.',
    )
    expect(read(page, createElement(Calls, { ...found, recorded: undefined }))).not.toContain('gravações até')
  })

  test('leads to the table of the program, where everybody can read it', () => {
    expect(drawn(PROGRAM_PAGE, createElement(Calls, found))).toContain(`href="${found.tableAt}"`)
    const { tableAt: _, ...hidden } = found
    expect(drawn(PROGRAM_PAGE, createElement(Calls, hidden))).not.toContain('own table')
  })
})

describe('a text that a person pastes', () => {
  test('is a call like the others, with its own words for what is pasted', () => {
    expect(found.pasted.map(({ standing, text, to }) => [standing, text.en, to.en])).toEqual([
      ['on', 'JSON data', 'jq'],
      ['asks', 'Web page', 'html-to-markdown'],
      ['off', 'JSON data', 'TOON'],
    ])
  })

  test('is said on the page of its tool, beside what the commands do', () => {
    expect(callOf('toon', found)).toMatchObject({
      title: { en: 'Setsuzoku does not call TOON.' },
      why: { en: 'A simple way may do as well.' },
    })
    expect(callOf('html-to-markdown', found).title.en).toBe(
      'Setsuzoku asks you before it calls html-to-markdown.',
    )
    expect(callOf('jq', found)).toMatchObject({
      title: { 'pt-br': 'O Setsuzoku só chama o jq com JSON colado, onde ganha.' },
      why: { 'pt-br': expect.stringMatching(/^Em `cat arquivo\.json`, ainda não: a economia no comando /) },
    })
  })
})

const HIDDEN: Source = { repository: '', released: false }
const PUBLIC: Source = { repository: 'https://github.com/example/our-tool', released: false }
const RELEASED: Source = { ...PUBLIC, released: true }

/** The part of the card that is open. */
const opened = (html: string): string | undefined =>
  /data-open="true" aria-labelledby="parts-(\w+)"/.exec(html)?.[1]

const card = (part?: (typeof PARTS)[number]): ReactElement =>
  createElement(PartsCard, { ...found, ...HIDDEN, part })

describe('the page for somebody who never heard of it', () => {
  test('starts with one claim, one line and one button to the install part; the rest is among the questions', () => {
    for (const [prefix, language] of BOTH) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Hero, HIDDEN))
      expect(CLAIM[language].split(' ').length).toBeLessThanOrEqual(5)
      for (const words of [CLAIM, BETWEEN]) expect(html).toContain(words[language])
      expect(html).not.toContain(WHAT[language])
      expect(ASKED.map(({ answer }) => answer)).toContain(WHAT)
      expect(html.match(/k-primary/g) ?? []).toHaveLength(1)
      expect(html).toContain(`href="${prefix}${partPath('install')}#${CARD}"`)
    }
  })

  test('leads to the code beside that button as soon as everybody can read it', () => {
    for (const [prefix, language] of BOTH) {
      const hero = (source: Source): string => read(`${prefix}${PROGRAM_PAGE}`, createElement(Hero, source))
      expect(hero(HIDDEN)).toContain(NOT_PUBLIC[language])
      for (const source of [PUBLIC, RELEASED]) {
        expect(hero(source)).toContain(`[${CODE[language]}](${source.repository})`)
        expect(hero(source)).not.toContain(NOT_PUBLIC[language])
      }
    }
  })

  test('opens the part that its address names, and an old place on the page too', () => {
    expect(opened(drawn(PROGRAM_PAGE, card()))).toBe('how')
    for (const part of PARTS.slice(1)) {
      const html = drawn(partPath(part), card(part))
      expect(opened(html)).toBe(part)
      expect(html).toContain(`aria-current="page" href="${partPath(part)}"`)
    }
  })

  test('has every part in the page, whichever is open, so that programs read all of it', () => {
    const text = read(PROGRAM_PAGE, card())
    for (const words of ['A command runs', 'rtk', NOT_PUBLIC.en, ASKED[0]?.asks.en ?? ''])
      expect(text).toContain(words)
    expect(text.match(/^## .+$/gm)).toHaveLength(PARTS.length)
  })

  test('names no call by the id that only the program needs, except in the command that takes it', () => {
    const text = read(PROGRAM_PAGE, createElement(PartsCard, { ...found, ...RELEASED })).replace(
      `${PROGRAM_ID} switch jq.pasted-json off`,
      '',
    )
    for (const { id } of [...CALLS, ...KNOWN].filter((one) => one.id.includes('.') && !one.id.includes(' ')))
      expect(text).not.toContain(id)
  })

  test('answers what people ask first, in both languages', () => {
    for (const [prefix, language] of BOTH) {
      const text = read(`${prefix}${PROGRAM_PAGE}`, createElement(Questions))
      for (const { asks, answer } of ASKED) {
        expect(text).toContain(asks[language])
        expect(text).toContain(answer[language])
      }
    }
  })
})

describe('the install part', () => {
  test('shows no command while nobody else can read the code, and says that it opens soon', () => {
    for (const [prefix, language] of BOTH) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Install, HIDDEN))
      expect(html).toContain(NOT_PUBLIC[language])
      expect(html).not.toMatch(/<code|GitHub|curl/)
    }
  })

  test('says how to build it and where it runs before the first release, without a line that fails', () => {
    for (const [prefix, soon] of [
      ['', 'The first version comes soon'],
      ['/pt-br', 'A primeira versão sai em breve'],
    ] as const) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Install, PUBLIC))
      const text = toMarkdown(`<main>${html}</main>`, () => []).replaceAll('**', '')
      for (const words of [soon, 'Docker', '`./build.sh`', 'x86-64']) expect(text).toContain(words)
      expect(text).not.toMatch(/curl|install\.sh/)
      for (const words of Object.values(NOT_PUBLIC)) expect(text).not.toContain(words)
    }
  })

  test('shows how to get it, stop it and take it away as soon as the first release is out', () => {
    const part = createElement(Install, RELEASED)
    const text = read(PROGRAM_PAGE, part)
    expect(text).not.toContain('comes soon')
    expect(text).toContain(
      'curl -fsSL https://raw.githubusercontent.com/example/our-tool/main/install.sh | sh',
    )
    for (const command of ['setup --yes', 'switch jq.pasted-json off', 'off', 'removal --yes'])
      expect(text).toContain(`${PROGRAM_ID} ${command}`)
  })
})

describe('what only the next version has', () => {
  const news = KNOWN.filter(({ next }) => next)
  const { rows: added, ...rest } = selectOf(news, new Map())

  test('says so in every line about it, in both languages, and in the counts', () => {
    for (const [page, at] of [
      [PROGRAM_PAGE, NEXT.en],
      [`/pt-br${PROGRAM_PAGE}`, NEXT['pt-br']],
    ] as const) {
      const html = drawn(page, createElement(Calls, { rows: added, ...rest, questions: 11 }))
      expect(html.split(at)).toHaveLength(added.length + 1)
    }
    const on = added.filter(({ standing }) => standing === 'on').length
    expect(countsSaid('en', rest.counts)).toContain(on ? `${on} on (${on} ${NEXT.en})` : '0 on')
  })

  test('is off without a number while no test has read it', () => {
    const open = added.filter(({ reason }) => reason === 'no-test')
    expect(open.map(({ standing, brief, loses, toned }) => [standing, brief, loses, toned.tone])).toEqual(
      open.map(() => ['off', undefined, undefined, 'none']),
    )
  })
})

describe('the way to the table of our own program', () => {
  test('names the version to install while the table is of the next one', () => {
    const html = drawn(PROGRAM_PAGE, createElement(Calls, { ...found, installed: '0.1.0' }))
    expect(html).toContain('This is the table of the next version')
    expect(html).toContain('Today you install version <a href="https://example.com/table">0.1.0')
  })
})
