import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createElement, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { PROGRAM_ID, PROGRAM_PAGE } from '../../../src/data/program.ts'
import type { Call } from '../../../src/data/select.ts'
import type { Words } from '../../../src/data/status.ts'
import { choice, REASONS, tableOf, way } from '../../../src/machine/invented-best.ts'
import { invented } from '../../../src/machine/invented.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { trial } from '../../../src/machine/trial.ts'
import { best, choiceRows, type Row } from '../best/data.server.ts'
import { ToolCall } from './call.tsx'
import { ofTool, selectOf, type CallRow, type Off, type OfTool, type Select } from './data.server.ts'
import { Example } from './example.tsx'
import { Hero } from './hero.tsx'
import { OneForAll, OurTools } from './home.tsx'
import { Install } from './install.tsx'
import { lineOf } from './line.tsx'
import { CallList } from './list.tsx'
import { pairOf } from './pair.ts'
import { ASKED, Questions } from './questions.tsx'
import { Try } from './try.tsx'
import {
  countsSaid,
  DOES,
  INSTALL,
  NOT_PUBLIC,
  OWN_TEST,
  OWN_TEST_AT,
  REPEAT_AT,
  saidOf,
  SEE,
  WHAT,
  type Counts,
  type Said,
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

const file = (call: string, tool: string, ending: string, id: string, side: string): Call => ({
  call,
  tool,
  typed: 'cat',
  ending,
  test: id,
  side,
})

/** Calls in the form of the list that our own tool gives; the last three have no result. */
const CALLS: Call[] = [
  file('ast-grep.outline', 'ast-grep', '.py', 'ast-grep-outline', 'outline'),
  file('esbuild.js', 'esbuild', '.js', 'esbuild-minify', 'minify'),
  file('html.page', 'html-to-markdown', '.html', 'html-to-markdown', 'html2markdown'),
  file('jq.json', 'jq', '.json', 'toon-json', 'jq-compact'),
  file('toon.json', 'toon', '.json', 'toon-json', 'toon'),
  { call: 'rtk.grep', tool: 'rtk', typed: 'grep', test: 'rtk-grep', side: 'rtk' },
  {
    call: 'grep-short.tree',
    plain: 'git grep -n --heading',
    typed: 'grep -rn',
    test: 'rtk-grep',
    side: 'expert-flags',
  },
  { call: 'rtk.wc', tool: 'rtk', typed: 'wc -l', test: 'rtk-wc', side: 'rtk' },
  { call: 'wc-short.lines', plain: 'wc -l < file', typed: 'wc -l', test: 'rtk-wc', side: 'expert-flags' },
  { call: 'rtk.git-branch', tool: 'rtk', typed: 'git branch -a', test: 'rtk-git-branch', side: 'rtk' },
  { call: 'caveman.caveman', tool: 'caveman' },
  { call: 'caveman.ultracave', tool: 'caveman' },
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
  const questions = REASONS.length - 2
  found = { ...selectOf(CALLS, rows), questions, near: 9 / questions, most: 2 }
})
afterAll(end)

describe('what our own tool does with a call today', () => {
  test('is decided by the table alone: on, a yes to ask for, the last proof to wait for, or off', () => {
    expect(found.counts).toEqual({ all: 12, on: 1, asks: 1, waits: 4, off: 6 })
    expect(found.on.map(({ id }) => id)).toEqual(['esbuild.js'])
    expect(found.asks.map(({ id }) => id)).toEqual(['html.page'])
    expect(found.waits.map(({ id }) => id)).toEqual([
      'rtk.wc',
      'grep-short.tree',
      'wc-short.lines',
      'jq.json',
    ])
  })

  test('is off with the name of the question that said no, and a call without a result says so', () => {
    expect(found.off.map(({ no, who }) => [no.en, who.en])).toEqual([
      ['A simple way may do as well', 'TOON: cat file.json'],
      ['Something is lost', 'ast-grep: cat file.py'],
      ['No proven saving', 'rtk: grep'],
      ['No test yet', 'rtk: git branch -a · caveman'],
    ])
    const untested = found.off.at(-1)?.rows ?? []
    expect(untested.map(({ id, setting }) => [id, setting?.en])).toEqual([
      ['rtk.git-branch', undefined],
      ['caveman.caveman', undefined],
      ['caveman.ultracave', 'ultracave'],
    ])
    expect(untested[0]?.why.en).toBe('We did not test this call yet.')
    expect(untested[1]?.why.en).toContain('text for the start of a session')
  })

  test('is off for every call while nothing is chosen', () => {
    const { counts, examples, off } = selectOf(CALLS, new Map())
    expect(counts).toEqual({ all: 12, on: 0, asks: 0, waits: 0, off: 12 })
    expect(off).toHaveLength(1)
    expect(examples).toEqual([])
  })

  test('names a price where whole jobs decided, and text to read everywhere else', () => {
    expect(found.asks[0]?.brief).toMatchObject({ number: { en: '42%' }, of: { en: 'cheaper whole jobs' } })
    expect(found.waits[0]?.brief).toMatchObject({ number: { en: '36%' }, of: { en: 'less to read' } })
  })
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
    const without = new Map([...rows].filter(([, row]) => !row.on))
    expect(selectOf(CALLS, without).examples[0]?.typed.en).toBe('wc -l')
  })

  test('tells no story twice', () => {
    const lost = rows.get('ast-grep-outline outline')
    if (!lost) throw new Error('no row that loses something')
    const more = new Map(rows).set('again x', { ...lost, choice: { ...lost.choice, job: 'find files' } })
    const again: Call = { call: 'again.x', tool: 'ast-grep', typed: 'find', test: 'again', side: 'x' }
    const { counts, examples } = selectOf([...CALLS, again], more)
    expect(counts.off).toBe(7)
    expect(examples.map(({ id }) => id)).toEqual(found.examples.map(({ id }) => id))
  })

  test('shows one command, the ways that it has, and where it goes', () => {
    const text = read(PROGRAM_PAGE, createElement(Try, found))
    expect(text).toContain('A command comes in `cat file.js`')
    expect(text).toContain('Proven · The winner does it · esbuild')
    expect(text).not.toContain('A command comes in `wc -l`')

    const today = { ...found, examples: found.examples.slice(1) }
    const waiting = read(`/pt-br${PROGRAM_PAGE}`, createElement(Try, today))
    expect(waiting).toContain('Um comando chega `wc -l`')
    expect(waiting).toContain('rtk · 36% menos para ler (9 de 11 perguntas) espera a última prova')
    expect(waiting).toContain('Com prova · A que ganhou faz · nenhuma ainda para este comando')
  })

  test('stands still in the page as it is sent, and holds every command for the one who picks', () => {
    const html = drawn(PROGRAM_PAGE, createElement(Try, found))
    expect(html).not.toContain('sel-clock')
    expect(html.match(/type="radio"/g)).toHaveLength(6)
    expect(html.match(/class="sel-flow"/g)).toHaveLength(6)
    expect(html.match(/data-shown/g)).toHaveLength(1)
  })
})

describe('the counts of today', () => {
  const today: Counts = { all: 32, on: 0, asks: 2, waits: 9, off: 21 }

  test('start with what is closest and keep the zero, until a call is on', () => {
    expect(saidOf(today)).toEqual(['waits', 'asks', 'on'])
    expect(saidOf({ ...today, asks: 0 })).toEqual(['waits', 'on'])
    expect(saidOf({ ...today, on: 1 })).toEqual(['on', 'waits', 'asks'])
  })

  test('say what came out and what is missing, for one and for many, in both languages', () => {
    expect(countsSaid('en', today)).toBe(
      '9 shorter, nothing lost: wait for the last proof; 2 cheaper: wait for your yes; 0 on today',
    )
    expect(countsSaid('pt-br', today)).toBe(
      '9 mais curtas, nada se perde: esperam a última prova; 2 mais baratas: esperam o seu sim; 0 ligadas hoje',
    )
    const single = { all: 3, on: 1, asks: 1, waits: 1, off: 0 }
    expect(countsSaid('en', single)).toBe(
      '1 on today; 1 shorter, nothing lost: waits for the last proof; 1 cheaper: waits for your yes',
    )
    expect(countsSaid('pt-br', single)).toBe(
      '1 ligada hoje; 1 mais curta, nada se perde: espera a última prova; 1 mais barata: espera o seu sim',
    )
  })
})

describe('what the home leads to', () => {
  const counts: Counts = { all: 32, on: 0, asks: 2, waits: 9, off: 21 }
  const ours = { counts, near: 0.8, tools: ['rtk', 'toon'] }
  const homes = [
    ['/', 'en', PROGRAM_PAGE],
    ['/pt-br', 'pt-br', `/pt-br${PROGRAM_PAGE}`],
  ] as const

  test.each(homes)('is on %s the program first, with the tools, the counts and its page', (page, ...rest) => {
    const [language, link] = rest
    const text = read(page, createElement(OurTools, { ours }))
    expect(text).toContain('- rtk\n- TOON')
    for (const line of countsSaid(language, counts).split('; ')) expect(text).toContain(`- ${line}`)
    expect(text).toContain(`[${SEE[language]}](${link}.md)`)
    expect(text.indexOf(DOES[language])).toBeLessThan(text.indexOf(OWN_TEST.name[language]))
  })

  test.each(homes)(
    'is on %s the bench beside it, for a tool of one own and to repeat ours',
    (page, language) => {
      const html = drawn(page, createElement(OurTools, { ours }))
      for (const words of Object.values(OWN_TEST)) expect(html).toContain(words[language])
      expect(html).toContain(`href="${OWN_TEST_AT}"`)
      expect(html).toContain(`href="${REPEAT_AT}"`)
      expect(html.match(/k-primary/g)).toHaveLength(1)
    },
  )

  test('is the bench alone before the benchmark has chosen', () => {
    const text = read('/', createElement(OurTools, {}))
    expect(text).toContain(OWN_TEST.name.en)
    expect(text).not.toContain(DOES.en)
  })
})

describe('the way from one to the other', () => {
  test('stands at the foot of both pages, in both languages', () => {
    expect(read(PROGRAM_PAGE, createElement(Questions))).toContain(
      `Is your tool missing? [Test it with the same bench](${OWN_TEST_AT}).`,
    )
    expect(read(`/pt-br${PROGRAM_PAGE}`, createElement(Questions))).toContain(`](${OWN_TEST_AT}).`)
  })

  test('leads to places that our README has', () => {
    const readme = readFileSync(join(import.meta.dir, '../../../../../README.md'), 'utf8')
    for (const at of [OWN_TEST_AT, REPEAT_AT])
      expect(readme).toMatch(new RegExp(`id="${new URL(at).hash.slice(1)}"`))
  })
})

describe('the list', () => {
  test('gives every call with its number and its test, in the order of the counts', () => {
    const text = read(PROGRAM_PAGE, createElement(CallList, found))
    expect(text.match(/^### .+$/gm)).toEqual([
      '### 1 on',
      '### 4 wait for the last proof',
      '### 1 waits for your yes',
      '### 6 off',
    ])
    expect(text).toMatch(/`wc -l` \S*rtk[^]*?36% less to read/)
    expect(text).toMatch(/`wc -l` \S*`wc -l < file`[^]*?28% less to read/)
    expect(text).toContain('](/ai/esbuild/tests/esbuild-minify.md)')
    expect(text).toContain('All shorter ways without a loss take at most 2.0% off the price of a usual job.')
    for (const { call } of CALLS) expect(text).not.toContain(call)
  })
})

const texts = (): Select => {
  const table = best()
  if (!table) throw new Error('no table')
  return { ...selectOf(CALLS, rows, table.pasted), questions: 11 }
}

describe('a text that a person pastes', () => {
  test('is a job of its own: counted with the calls, which alone keep their own counts', () => {
    const { counts, commands, pasted } = texts()
    expect(commands).toEqual(found.counts)
    expect(counts).toEqual({ all: 15, on: 2, asks: 2, waits: 4, off: 7 })
    expect(pasted.map(({ standing, text, to }) => [standing, text.en, to.en])).toEqual([
      ['on', 'JSON data', 'jq'],
      ['asks', 'Web page', 'html-to-markdown'],
      ['off', 'JSON data', 'TOON'],
    ])
  })

  test('stands above the commands, with where each text stands today', () => {
    const text = read(PROGRAM_PAGE, createElement(CallList, texts()))
    expect(text.indexOf('## Text that you paste')).toBeGreaterThanOrEqual(0)
    expect(text.indexOf('## Text that you paste')).toBeGreaterThan(text.indexOf('## What it calls today'))
    expect(text.indexOf('## Text that you paste')).toBeLessThan(text.indexOf('## Commands'))
    for (const words of ['JSON data', 'Web page', 'waits for your yes']) expect(text).toContain(words)
    expect(read(`/pt-br${PROGRAM_PAGE}`, createElement(CallList, texts()))).toContain(
      '## Texto que você cola',
    )
  })

  test('is said in the line of its tool, after what the commands do', () => {
    const all = texts()
    expect(lineOf('en', ofTool('toon', all))).toBe(
      'does not call TOON at any command today: a simple way may do as well. For pasted JSON data, it does not call TOON: it is not proven better than JSON without spaces.',
    )
    expect(lineOf('en', ofTool('html-to-markdown', all))).toContain(
      'For pasted web pages, it calls html-to-markdown only after your yes, because something gets lost.',
    )
    expect(lineOf('pt-br', ofTool('jq', all))).toContain('Com JSON colado, ele chama jq sozinho.')
  })
})

describe('the page for somebody who never heard of it', () => {
  test('starts with what it is, one button to the install part and three steps', () => {
    for (const [prefix, language] of BOTH) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Hero, { repository: '' }))
      expect(html).toContain(WHAT[language])
      expect(html.match(/k-primary/g) ?? []).toHaveLength(1)
      expect(html).toContain(`href="#${INSTALL}"`)
      expect(html.match(/<li>/g)).toHaveLength(3)
    }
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

const rowFor = (id: string, tool: string | undefined, change: number, reason = 'proven'): CallRow => ({
  id,
  typed: same(id),
  to: same(tool ?? `${id} -c`),
  tool,
  standing: reason === 'proven' ? 'on' : 'off',
  reason,
  no: same('no'),
  brief: { number: same(`${-change}%`), of: same('less to read') },
  why: same('why'),
  tinted: [],
  passed: 0,
  change,
})
const offFor = (reason: string, calls: CallRow[]): Off => ({
  reason,
  no: same('no'),
  who: same(''),
  rows: calls,
})

describe('the example', () => {
  test('takes a command that a tool gets, and one of the same tool that loses something', () => {
    const { handed, alone } = pairOf({
      on: [rowFor('typed-shorter', undefined, -30), rowFor('count', 'one', -20)],
      off: [
        offFor('no-saving', [rowFor('even', 'one', -1, 'no-saving')]),
        offFor('no-quality', [
          rowFor('other', 'two', -60, 'no-quality'),
          rowFor('search', 'one', -40, 'no-quality'),
        ]),
      ],
    })
    expect(handed?.id).toBe('count')
    expect(alone?.id).toBe('search')
  })

  test('shows what is left of the text with it and without it, and leaves the other command whole', () => {
    const text = read(
      PROGRAM_PAGE,
      createElement(Example, {
        on: [rowFor('count', 'one', -20)],
        off: [offFor('no-quality', [rowFor('search', 'one', -40, 'no-quality')])],
      }),
    )
    expect(text.match(/\d+%/g)?.slice(0, 5)).toEqual(['20%', '100%', '80%', '100%', '100%'])
    expect(text).toContain('one stays out.')
  })

  test('is no part of the page while no command has a result', () => {
    expect(drawn(PROGRAM_PAGE, createElement(Example, { on: [], off: [] }))).toBe('')
  })
})

describe('the install part', () => {
  const ADDRESS = 'https://github.com/example/our-tool'

  test('shows no command while there is no public address, and says that it opens soon', () => {
    for (const [prefix, language] of BOTH) {
      const html = drawn(`${prefix}${PROGRAM_PAGE}`, createElement(Install, { repository: '' }))
      expect(html).toContain(NOT_PUBLIC[language])
      expect(html).not.toMatch(/<code|GitHub|curl/)
    }
  })

  test('shows how to get it, stop it and take it away as soon as the address is there', () => {
    const part = createElement(Install, { repository: ADDRESS })
    const html = drawn(PROGRAM_PAGE, part)
    expect(html).toContain(`href="${ADDRESS}"`)
    expect(html).not.toContain(NOT_PUBLIC.en)
    const text = read(PROGRAM_PAGE, part)
    expect(text).toContain(
      'curl -fsSL https://raw.githubusercontent.com/example/our-tool/main/install.sh | sh',
    )
    for (const command of ['setup --yes', 'switch rtk.wc off', 'off', 'removal --yes'])
      expect(text).toContain(`${PROGRAM_ID} ${command}`)
  })
})

const LOST: Words = { en: 'Something is lost', 'pt-br': 'Algo se perde' }
const NO_SAVING: Words = { en: 'No proven saving', 'pt-br': 'Sem economia comprovada' }

/** What our own tool does with one tool, as commands and reasons that a test makes up. */
function of(
  tool: string,
  { on = [], asks = [], waits = [] }: Partial<Record<Said, string[]>> = {},
  off: [no: Words, count: number][] = [],
  sessions = false,
): OfTool {
  const out = off.reduce((sum, [, count]) => sum + count, 0)
  const [ons, ask, wait] = [on.length, asks.length, waits.length]
  return {
    tool,
    counts: { all: ons + ask + wait + out, on: ons, asks: ask, waits: wait, off: out },
    typed: { on: on.map(same), asks: asks.map(same), waits: waits.map(same) },
    off: off.map(([no, count]) => ({ reason: no.en, no, count })),
    sessions,
    pasted: [],
  }
}

describe('the line about one tool', () => {
  test.each<[name: string, OfTool, en: string, pt: string]>([
    [
      'one command on',
      of('rtk', { on: ['wc -l'] }, [
        [LOST, 6],
        [NO_SAVING, 4],
      ]),
      'calls rtk only for `wc -l` today. 10 others are off: something is lost (6), no proven saving (4).',
      'hoje só chama rtk em `wc -l`. 10 outros ficam de fora: algo se perde (6), sem economia comprovada (4).',
    ],
    [
      'none on, one that waits',
      of('rtk', { waits: ['wc -l'] }, [[LOST, 10]]),
      'calls rtk for none of 11 commands today. `wc -l` waits for the last proof. 10 others are off: something is lost.',
      'não chama rtk em nenhum dos 11 comandos hoje. `wc -l` espera a última prova. 10 outros ficam de fora: algo se perde.',
    ],
    [
      'some of each',
      of('rtk', { on: ['wc -l'], asks: ['cat a.html'], waits: ['ls', 'find'] }, [[LOST, 1]]),
      'calls rtk only for `wc -l` today. `cat a.html` waits for your yes. `ls` and `find` wait for the last proof. 1 other is off: something is lost.',
      'hoje só chama rtk em `wc -l`. `cat a.html` espera o seu sim. `ls` e `find` esperam a última prova. 1 outro fica de fora: algo se perde.',
    ],
    [
      'every command on',
      of('rtk', { on: ['ls', 'find', 'wc -l'] }),
      'calls rtk for `ls`, `find`, and `wc -l` today.',
      'hoje chama rtk em `ls`, `find` e `wc -l`.',
    ],
    [
      'nothing but off',
      of('rtk', {}, [[LOST, 3]]),
      'calls rtk for none of 3 commands today. 3 are off: something is lost.',
      'não chama rtk em nenhum dos 3 comandos hoje. 3 ficam de fora: algo se perde.',
    ],
    [
      'its only command on',
      of('esbuild', { on: ['cat a.js'] }),
      'calls esbuild for `cat a.js` today.',
      'hoje chama esbuild em `cat a.js`.',
    ],
    [
      'its only command waits for a person',
      of('html-to-markdown', { asks: ['cat a.html'] }),
      'does not call html-to-markdown by itself: whole jobs get cheaper, but the text loses something. It waits for your yes.',
      'não chama html-to-markdown sozinho: a tarefa inteira fica mais barata, mas o texto perde algo. Ele espera o seu sim.',
    ],
    [
      'its only command waits for a test',
      of('jq', { waits: ['cat a.json'] }),
      'does not call jq yet: it waits for the last proof, a test with whole jobs.',
      'ainda não chama jq: falta a última prova, um teste com tarefas inteiras.',
    ],
    [
      'its only command off',
      of('ast-grep', {}, [[LOST, 1]]),
      'does not call ast-grep today: something is lost.',
      'não chama ast-grep hoje: algo se perde.',
    ],
    [
      'texts for a session that are off',
      of(
        'caveman',
        {},
        [
          [NO_SAVING, 1],
          [{ en: 'No test yet', 'pt-br': 'Ainda sem teste' }, 2],
        ],
        true,
      ),
      'does not start a session with caveman today: no proven saving (1), no test yet (2).',
      'não começa uma sessão com caveman hoje: sem economia comprovada (1), ainda sem teste (2).',
    ],
    ['nothing at all', of('yek'), 'does not call yek yet.', 'ainda não chama yek.'],
  ])('says %s in both languages', (_, own, en, pt) => {
    expect([lineOf('en', own), lineOf('pt-br', own)]).toEqual([en, pt])
  })

  test('says that a session starts with a text once that is on', () => {
    const own: OfTool = {
      ...of('caveman', {}, [[NO_SAVING, 2]], true),
      counts: { all: 3, on: 1, asks: 0, waits: 0, off: 2 },
    }
    expect([lineOf('en', own), lineOf('pt-br', own)]).toEqual([
      'starts a session with caveman today.',
      'hoje começa uma sessão com caveman.',
    ])
  })

  test('counts the commands of a tool by their best way, and the reasons with a test before those without', () => {
    const counted = ofTool('rtk', selectOf(CALLS, rows))
    expect(counted.counts).toEqual({ all: 3, on: 0, asks: 0, waits: 1, off: 2 })
    expect(counted.typed.waits.map(({ en }) => en)).toEqual(['wc -l'])
    expect(counted.off.map(({ no, count }) => [no.en, count])).toEqual([
      ['No proven saving', 1],
      ['No test yet', 1],
    ])
  })

  test('stands under the call to our program, with its commands as code', () => {
    const line = createElement(ToolCall, { of: of('rtk', { on: ['wc -l'] }), whole: true })
    expect(drawn('/ai/rtk', line)).toContain('calls rtk for <code>wc -l</code> today.')
  })
})

/** As many calls of each kind as a state needs, all with one of the results above. */
const callsOf = ({ on, asks, waits }: Record<Said, number>): Call[] =>
  (
    [
      [on, 'esbuild', 'esbuild-minify', 'minify'],
      [asks, 'html-to-markdown', 'html-to-markdown', 'html2markdown'],
      [waits, 'jq', 'toon-json', 'jq-compact'],
      [1, 'rtk', 'rtk-grep', 'rtk'],
    ] as const
  ).flatMap(([many, tool, id, side]) =>
    Array.from({ length: many }, (_, index): Call => {
      const call = `${tool}.${index}`
      return { call, tool, typed: `${tool} ${index}`, test: id, side }
    }),
  )

describe('every state that the results can bring', () => {
  test.each<[Record<Said, number>, en: string[], pt: string[]]>([
    [{ on: 0, asks: 0, waits: 0 }, ['0 on today'], ['0 ligadas hoje']],
    [
      { on: 0, asks: 0, waits: 1 },
      ['1 shorter, nothing lost: waits for the last proof', '0 on today'],
      ['1 mais curta, nada se perde: espera a última prova', '0 ligadas hoje'],
    ],
    [{ on: 1, asks: 0, waits: 0 }, ['1 on today'], ['1 ligada hoje']],
    [
      { on: 5, asks: 2, waits: 0 },
      ['5 on today', '2 cheaper: wait for your yes'],
      ['5 ligadas hoje', '2 mais baratas: esperam o seu sim'],
    ],
    [{ on: 12, asks: 0, waits: 0 }, ['12 on today'], ['12 ligadas hoje']],
  ])('is said the same on the home and on the page: %o', (state, en, pt) => {
    const drawnFrom = { ...selectOf(callsOf(state), rows), questions: 11, near: undefined, most: 2 }
    for (const [prefix, lines] of [
      ['', en],
      ['/pt-br', pt],
    ] as const) {
      const home = read(`${prefix}/`, createElement(OneForAll, drawnFrom))
      const list = read(`${prefix}${PROGRAM_PAGE}`, createElement(CallList, drawnFrom))
      const said = lines.map((line) => `- ${line}`).join('\n')
      expect(home).toContain(said)
      expect(list).toContain(said)
      const open = state.asks + state.waits > 0
      for (const text of [home, list]) expect(/wait|espera/.test(text)).toBe(open)
      expect(/Every question got a yes|Toda pergunta teve sim/.test(list)).toBe(state.on > 0)
      expect(/No call has passed|Nenhuma chamada passou/.test(list)).toBe(state.on === 0)
      expect(list).toMatch(/take at most 2\.0% off|tiram no máximo 2,0% do/)
    }
  })
})
