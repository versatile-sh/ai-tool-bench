import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { LENGTHS } from '../../../src/data/flavor-lengths.ts'
import { PROGRAM_ID, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { TABLE } from '../../../src/data/select-calls.server.ts'
import { kindsAsked, switchOnOf } from '../../../src/data/short-outputs.server.ts'
import type { Words } from '../../../src/data/status.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { dataRoot } from '../../../src/root.ts'
import { choiceRows } from '../best/data.server.ts'
import { COUNTS, flavorRows, type FlavorRow } from '../flavors/rows.ts'
import { digestOf } from '../summary/data.server.ts'
import { select, type CallRow } from './data.server.ts'
import { CUT_TEXTS } from './gain-words.ts'
import { gains, ownGains, whenOf, type Own } from './gains.server.ts'
import { Gains } from './gains.tsx'

const [found, today] = [gains(), select()]
const [digest, switchOn] = [digestOf('ai', 'flavors'), switchOnOf('flavors')]
if (!found?.start || !today || !digest || !switchOn) throw new Error('the block has no results')
const { start } = found
const flavors = flavorRows(digest, switchOn, kindsAsked())

const drawn = (prefix: string): string =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [`${prefix}${PROGRAM_PAGE}`] },
      createElement(Gains, { of: found, all: today.counts.all }),
    ),
  )
const [english, portuguese] = [drawn(''), drawn('/pt-br')]
const plain = (html: string): string => toMarkdown(`<main>${html}</main>`, () => []).replaceAll('**', '')

const rowOf = (id: string): Own => {
  const row = found.own.find((one) => one.id === id)
  if (!row) throw new Error(`no row for ${id}`)
  return row
}
const saidIn = (words: Words[]): string[] => words.map(({ en }) => en)

const read = (file: string): string => readFileSync(join(dataRoot(), file), 'utf8')
const at = (standing: CallRow['standing'], next?: boolean, id = 'none') => whenOf({ id, standing, next })
const counted = (text: string): number => Number(text.replaceAll(',', ''))

describe('a tool that wins', () => {
  test('is called only where whole jobs got cheaper, and never beside a form of ours that does it', () => {
    expect(found.called.map(({ tool }) => tool)).toEqual(['jq', 'graphify', 'html-to-markdown', 'esbuild'])
    for (const { part, right, badge } of found.called) {
      expect(part?.of).toBe('price')
      expect(part?.is).toBeLessThan(100)
      expect(right?.of).toBeGreaterThan(0)
      expect(badge.en).toEndWith('cheaper')
    }
  })

  test('is green only when it never asks first', () => {
    const colours = found.called.map(({ tone, when }) => [when?.how, tone])
    expect(colours).toEqual([
      ['start', 'good'],
      ['start', 'good'],
      ['asks', 'even'],
      ['asks', 'even'],
    ])
  })
})

describe('a form of our own', () => {
  test('has one row for each form with numbers, and none for one without', () => {
    expect<string[]>(found.own.map(({ id }) => id)).toEqual(
      Object.keys(LENGTHS).filter((id) => id !== 'web page'),
    )
    expect(found.own.map(({ typed }) => typed)).not.toContain('grep -rn')
  })

  test('appears by its data alone, beside the tool that loses something there', () => {
    const shown = flavors.find(({ id }) => id === 'find')
    if (!shown) throw new Error('no form of a command')
    const added = (way: string): FlavorRow[] => [Object.assign({}, shown, { id: 'git log' as const, way })]
    const [row] = ownGains(added('git-short.log'), today.rows, choiceRows())
    expect(row).toMatchObject({ typed: 'git log', name: { en: 'Read the history of a project' } })
    expect(row?.others.map(({ tool, badge }) => [tool, badge.en])).toEqual([
      ['rtk', 'loses 599 of 3,278 names and lines'],
    ])
    expect(ownGains(added('nobody.knows'), today.rows, choiceRows())).toEqual([])
  })

  test('stands beside what rtk loses in the same command', () => {
    const lost = ['find', 'ls', 'git show', 'git diff'].map((id) =>
      rowOf(id).others.map(({ badge }) => badge.en),
    )
    expect(lost).toEqual([
      ['loses 299 of 876 names and lines'],
      ['loses 968 of 1,912 names and lines'],
      ['loses 314 of 1,136 names and lines'],
      ['loses 618 of 3,301 names and lines'],
    ])
    expect(rowOf('git blame').others).toEqual([])
  })

  test('takes what rtk did from the same count, and is red only where rtk lost something', () => {
    const said = [
      'grep',
      'git grep',
      'rg',
      'git log',
      'git ls-files',
      'grep -l',
      'git status --short',
    ].concat(['wc -l', 'several commands'])
    expect(said.map((id) => rowOf(id).others.map(({ tone, badge }) => [tone, badge.en]))).toEqual([
      [['bad', 'loses 300 of 2,829 facts']],
      [['even', 'loses nothing']],
      [['bad', 'loses 55 of 1,473 facts']],
      [['bad', 'loses 558 of 1,821 facts']],
      [['even', 'loses nothing']],
      [['even', 'loses nothing']],
      [['even', 'loses nothing']],
      [['bad', 'loses 3 of 849 facts']],
      [['bad', 'loses 771 of 5,688 facts']],
    ])
    for (const id of said) {
      const { own, when, way, links } = rowOf(id)
      expect([own.tone, when.how, when.version, when.out]).toEqual([
        'even',
        TABLE.start.includes(way!) ? 'start' : 'switch',
        '0.3.1',
        true,
      ])
      expect(way).toBeDefined()
      expect(saidIn(own.notes).join()).toMatch(/\d+ of 102 answers right/)
      expect(saidIn(own.notes)).toContain('whole job not tested')
      expect(links.map(({ name }) => name.en)).toEqual(
        expect.arrayContaining(['The questions to Claude', 'The count of 28 December']),
      )
    }
  })

  test('names the kind behind a shared number, and why some are not full', () => {
    expect(saidIn(rowOf('git grep').own.notes)).toContain('all searches together: grep, git grep, rg')
    expect(saidIn(rowOf('several commands').own.notes)).toContain('lines of several commands')
    for (const id of ['git status --short', 'wc -l'])
      expect(saidIn(rowOf(id).own.notes)).toContain(
        'asked only inside lines of several commands, never alone',
      )
    for (const [page, words] of [
      [english, 'that is the 99 of 102.'],
      [portuguese, 'por isso 99 de 102.'],
    ] as const)
      expect(plain(page)).toContain(words)
    expect(saidIn(rowOf('git grep').said).join()).not.toContain('evilginx2')
    for (const id of [
      'git log',
      'git ls-files',
      'grep -l',
      'git status --short',
      'wc -l',
      'several commands',
    ])
      expect(saidIn(rowOf(id).said).join()).toContain('evilginx2')
  })

  test('says so where rtk prints less only because it leaves facts out', () => {
    const less = found.own.filter(({ others }) =>
      others.some(({ notes }) =>
        saidIn(notes).includes('It prints less than ours because it leaves facts out.'),
      ),
    )
    expect(less.map(({ id }) => id)).toEqual(['git log', 'wc -l', 'several commands'])
  })

  test('has in the published count the numbers that the rows say', () => {
    const rows = read('docs/FUNCTIONS.md').matchAll(
      /^\| (.+?) \| \d+ \| [\d,]+ \| ([\d.]+)% \| (\d+) of ([\d,]+) \| ([\d.]+)% \| 0 \|$/gmu,
    )
    const published = new Map(
      [...rows].map(([, name = '', theirs, lost, of = '', ours]) => [
        name,
        [Number(ours), Number(theirs), Number(lost), counted(of)],
      ]),
    )
    const names: Partial<Record<string, string>> = {
      'grep -l': '`grep -l`, `git diff --name-only`',
      'several commands': 'lines of several commands',
    }
    for (const [form, { shorter, exam }] of Object.entries(LENGTHS).flatMap(([name, length]) =>
      'exam' in length ? [[name, length] as const] : [],
    ))
      expect([form, published.get(names[form] ?? `\`${form}\``)]).toEqual([
        form,
        [shorter, exam.rtk.shorter, exam.rtk.lost, exam.rtk.of],
      ])
  })

  test('shows the rows that people know first, and the rest behind one click', () => {
    const [, card = ''] = english.split('id="gn-own"')
    const [open = '', closed = ''] = card.split('more short forms')
    expect(open).toContain('Search for a text in files')
    expect(open).toContain('Lines of several commands')
    expect(open).not.toContain('Search with ripgrep')
    expect(closed).toContain('Search with ripgrep')
    expect(plain(english)).toContain('8 more short forms')
    expect(plain(portuguese)).toContain('Mais 8 formas curtas')
  })

  test('is green only where whole jobs are proven to be cheaper', () => {
    const [green, others] = [
      found.own.filter(({ own }) => own.tone === 'good'),
      found.own.filter(({ own }) => own.tone !== 'good'),
    ]
    expect(green.map(({ id, own }) => [id, own.badge.en])).toEqual([['json', '7.6% cheaper job']])
    for (const { id, own } of others.filter((one) => one.id !== 'pasted log')) {
      expect([id, own.tone]).toEqual([id, 'even'])
      expect(own.badge.en).toMatch(/^\d+% shorter text$/)
      expect(saidIn(own.notes)).toContain('whole job not tested')
    }
  })

  test('has no web page, and counts the right answers of a command', () => {
    expect(found.own.map(({ id }) => id)).not.toContain('web page')
    expect(saidIn(rowOf('find').own.notes)).toContain('102 of 102 answers right')
  })

  test('is compared with the other ways of the same test alone', () => {
    const [toon, ...more] = rowOf('json').others
    expect(more).toEqual([])
    expect(toon).toMatchObject({ tool: 'toon', tone: 'even', badge: { en: '5.4% cheaper job' } })
    expect(saidIn(toon?.notes ?? [])).toEqual(['294 of 299 jobs right'])
  })

  test('has logzip beside the form for logs, from the same jobs', () => {
    const { others, own, links } = rowOf('pasted log')
    expect(others).toMatchObject([{ tool: 'logzip', tone: 'even', badge: { en: '10% cheaper job' } }])
    expect(saidIn(others.flatMap(({ notes }) => notes))).toEqual(['114 of 120 jobs right'])
    expect(own).toMatchObject({ tone: 'even', badge: { en: '11% cheaper job' } })
    expect(saidIn(own.notes)).toEqual([
      '8,263 of 10,147 facts kept',
      'some times, paths and addresses cut in the middle',
      '118 of 120 jobs right',
    ])
    const said = saidIn(rowOf('pasted log').said).join(' ')
    expect(said).toContain(
      '1,417 of 1,998 clock times, 387 of 1,013 name=value pairs, 66 of 244 paths and 14 of 129 network addresses. Of the other facts, 6,763 of 6,763 are there.',
    )
    expect(rowOf('pasted log').when.how).toBe('asks')
    expect(links.map(({ href }) => href)).toContain('/ai/flavors/tests/work-pasted-log')
  })

  test('never sells more right answers from a shorter text as better work', () => {
    const more = flavors.filter(({ right }) => right && right.short > right.plain)
    expect(more.length).toBeGreaterThan(0)
    for (const { id } of more)
      expect(saidIn(rowOf(id).said)).toContain('More right ones here do not prove better work.')
  })

  test('has the command that switches it on, unless it is on by itself', () => {
    for (const { when, way } of found.own)
      expect(way === undefined).toBe(!['switch', 'start'].includes(when.how))
    expect(english).toContain(`${PROGRAM_ID} switch lists.find on`)
  })
})

describe('what is still in a text', () => {
  test('is what the published table says', () => {
    const rows = read('docs/FUNCTIONS.md').matchAll(
      /^\| (`?[\w -]+`?) \| ([\d,]+) of ([\d,]+) ([a-z ]+) \| ([^|]+) \|/gmu,
    )
    const table = [...rows].map(([, id = '', there = '', of = '', what = '', left = '']) => [
      id.replaceAll('`', '').toLowerCase(),
      counted(there),
      counted(of),
      what,
      /([\d,]+) of ([\d,]+) other facts/u.exec(left)?.slice(1).map(counted),
    ])
    expect(table.filter(([id]) => id !== 'web page')).toEqual(
      flavors.map(({ id, still, gone }) => [
        id,
        still.there,
        still.of,
        still.what,
        gone && [gone.lost, gone.of],
      ]),
    )
  })

  test('stands beside every form, and leads to that table', () => {
    for (const { own, links } of found.own) {
      expect(own.notes[0]?.en).toMatch(
        own.notes[1]?.en === CUT_TEXTS.en ? /^[\d,]+ of [\d,]+ .+ kept$/ : /^all [\d,]+ .+ kept$/,
      )
      expect(links.at(-1)?.href).toBe(`${COUNTS}#our-own-short-forms`)
    }
  })
})

describe('a loss that is avoided', () => {
  test('is never written as a saving', () => {
    expect(plain(english)).toContain('That avoids a loss; it is no saving.')
    expect(plain(portuguese)).toContain('Isso evita uma perda, não é economia.')
    const dearer = [...found.alone, ...found.further].filter(({ part }) => (part?.is ?? 0) > 100)
    expect(dearer.length).toBeGreaterThan(3)
    for (const { badge } of dearer) expect(badge.en).toMatch(/more (expensive|to read)$/)
    expect([...found.alone, ...found.further].filter(({ tone }) => tone === 'good')).toEqual([])
  })

  test('is red where a counted text got longer, and yellow where a price may be chance', () => {
    const tones = new Map(found.further.map(({ tool, tone, chance }) => [tool, [tone, chance]]))
    expect(tones.get('difftastic')).toEqual(['bad', undefined])
    expect(tones.get('yq')).toEqual(['bad', undefined])
    expect(tones.get('comby')).toEqual(['even', true])
  })

  test('starts with the dearest, names each tool once, and leaves out what stands beside ours', () => {
    expect(found.alone.slice(0, 3).map(({ tool }) => tool)).toEqual(['yek', 'tokensave', 'serena'])
    const beside = new Set(found.own.flatMap(({ others }) => others.flatMap(({ tool }) => tool ?? [])))
    const tools = [...found.alone, ...found.further].flatMap(({ tool }) => tool ?? [])
    expect(tools.filter((tool) => beside.has(tool))).toEqual([])
    expect(new Set(tools).size).toBe(tools.length)
  })

  test('has a reason behind every click', () => {
    for (const { said } of [...found.called, ...found.alone, ...found.further])
      expect(said.length).toBeGreaterThan(0)
  })
})

describe('the version of a way', () => {
  test('is the one that people have, or the next one', () => {
    expect(at('on')).toEqual({ how: 'on', version: TABLE.released.slice(1), out: true })
    expect(at('asks', true)).toEqual({ how: 'asks', version: TABLE.upcoming.slice(1), out: false })
    expect([at('waits').how, at('off').how]).toEqual(['switch', 'switch'])
    expect(at('waits', undefined, 'search.grep').how).toBe('start')
    expect(at('asks', undefined, 'page.pasted-page').how).toBe('asks')
  })

  test('is said to be out once the released version has it', () => {
    for (const { when } of found.own) expect([when.version, when.out]).toEqual(['0.3.1', true])
    expect(found.called.map(({ tool, when }) => [tool, when?.version, when?.how])).toEqual([
      ['jq', '0.3.1', 'start'],
      ['graphify', '0.3.1', 'start'],
      ['html-to-markdown', '0.3.1', 'asks'],
      ['esbuild', '0.3.1', 'asks'],
    ])
  })
})

describe('the lighter start', () => {
  test('says all three prices, and which of them no session ran', () => {
    for (const words of ['22% cheaper', '13% cheaper', 'about 5% cheaper', 'calculated'])
      expect(plain(english)).toContain(words)
    expect(plain(portuguese)).toContain('cerca de 5% mais barato')
  })

  test('is the choice of the person, and says what speaks against it', () => {
    expect(start.when).toEqual({ how: 'switch', version: '0.3.1', out: true })
    expect(start.four?.when).toEqual({ how: 'asks', version: '0.3.1', out: true })
    for (const words of [
      'Right jobs: 130 of 142, against 131 without it.',
      'Claude may miss a skill.',
      'A second test with 32 new jobs: 21% cheaper on its own, 10% cheaper right after another session, and no clear difference with all of the start stored. Right jobs: 118 of 128, against 124. So it stays off.',
      '29% cheaper on its own, 13% cheaper right after another session, and no clear difference with all of the start stored',
    ])
      expect(plain(english)).toContain(words)
  })

  test('is never green', () => {
    const [, card = ''] = english.split('id="gn-start"')
    expect(card.split('</section>')[0]).toContain('data-tone="even"')
    expect(card.split('</section>')[0]).not.toContain('data-tone="good"')
  })
})

describe('the whole block', () => {
  test('says that its numbers do not add up, and has no total', () => {
    expect(plain(english)).toContain('Each number comes from its own test, so they do not add up.')
    expect(plain(portuguese)).toContain('Cada número vem do seu próprio teste, então eles não se somam.')
    for (const html of [english, portuguese])
      expect(html).not.toMatch(/in total|altogether|no total|ao todo/i)
  })

  test('has words in both languages, without a dash or a doubt that nobody explains', () => {
    for (const html of [english, portuguese]) expect(html).not.toMatch(/\u2014|not proven|não comprovad/i)
    const calls = [...found.called, ...found.alone, ...found.further]
    const every = found.own
      .flatMap(({ name, own, said, others }) =>
        [name, own.badge].concat(
          said,
          others.map(({ badge }) => badge),
        ),
      )
      .concat(calls.flatMap(({ name, badge }) => [name, badge]))
    for (const words of every) expect(Object.values(words).every(Boolean)).toBe(true)
  })

  test('starts with everything closed, and no result is typed into it', () => {
    expect(english).not.toMatch(/<details[^>]* open/)
    for (const file of ['gains.tsx', 'gain-words.ts']) {
      const code = readFileSync(join(import.meta.dir, file), 'utf8').replaceAll('95%', '')
      expect(code.match(/\d+([.,]\d+)?%|\d+ (of|de) \d+/g) ?? []).toEqual([])
    }
  })
})
