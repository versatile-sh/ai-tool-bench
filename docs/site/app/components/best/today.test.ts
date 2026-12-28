import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { COST } from '../../../src/data/choices.ts'
import { languages } from '../../../src/languages.ts'
import { choice, tableOf, way } from '../../../src/machine/invented-best.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { trial } from '../../../src/machine/trial.ts'
import { evalList } from '../../../src/data/evals.server.ts'
import { answerOfSide, briefScoreOf } from '../score/data.server.ts'
import { best, type Dearer } from './data.server.ts'
import { groupsOf } from './groups.ts'
import { Today } from './today.tsx'
import { JOB_WORDS, listedJob, lossBadge, savedWords } from './words.ts'

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const LINKS = { kind: 'link addresses', lost: 12, of: 1568 }
const TITLES = { kind: 'titles', lost: 4, of: 48 }

const named = (change_pct: number, ...parts: object[]) => ({
  reason: 'named-loss',
  state: 'named_loss',
  loss: { words: 'things with a name', parts },
  saving: { test: 'work-pages', change_pct, examples: 11 },
})

const TABLE = tableOf(
  [
    choice(
      'html-to-markdown',
      'read a web page',
      'html2markdown',
      'html-to-markdown',
      named(-42, LINKS, TITLES),
    ),
    choice('rtk-git-log', 'read the history of a project', 'rtk', 'rtk', {
      reason: 'proven',
      state: 'on',
      change_pct: -25,
    }),
  ],
  [way('html-to-markdown', 'read a web page', 'strip-tags', 'one line of Perl', named(-46, TITLES))],
)

const DEARER: Dearer = {
  tool: 'three',
  name: 'Three',
  version: '3.1.4',
  job: { en: 'Read a whole folder', 'pt-br': 'Ler uma pasta inteira' },
  change: 99,
  why: { en: 'It hands over everything.', 'pt-br': 'Ele entrega tudo.' },
  test: { name: { en: 'A folder', 'pt-br': 'Uma pasta' }, href: '/ai/three/tests/whole' },
}

const drawn = (page: string, { proven = true, avoid = [DEARER] } = {}): string => {
  const found = best()
  if (!found) throw new Error('nothing is chosen')
  const { plain } = found
  const jobs = groupsOf(plain.concat(found.jobs))[0]?.jobs.filter(({ known }) => proven || known !== 'proven')
  const [folder] = found.jobs
  if (!folder) throw new Error('no job')
  const bare = avoid.length > 0 ? [Object.assign({}, folder, { id: 'read a whole folder', avoid })] : []
  const card = createElement(Today, { jobs: jobs ?? [], plain, bare, asked: 11 })
  return renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, card))
}

const read = (html: string): string => toMarkdown(`<main>${html}</main>`, () => []).replaceAll('**', '')

/** What stands on the page before anybody clicks. */
const atFirst = (html: string): string[] =>
  [...html.matchAll(/<summary[^>]*>([^]*?)<\/summary>/g)].map(([, line = '']) =>
    line
      .replaceAll(/<[^>]+>/g, ' ')
      .replaceAll(/\s+/g, ' ')
      .trim(),
  )

describe('the answers of today', () => {
  const { begin, end } = trial({ 'results/best.json': JSON.stringify(TABLE) })
  beforeAll(begin)
  afterAll(end)

  test('are one line each: the job, what to use for it and what comes out, a job without a proven way at the end', () => {
    expect(atFirst(drawn('/best'))).toEqual([
      'Read the history rtk 25% less to read',
      'Read a web page html-to-markdown 42% cheaper with a catch',
      'Read a whole folder Nothing installed no tested tool clearly saves',
    ])
    expect(atFirst(drawn('/pt-br/best'))).toEqual([
      'Ler o histórico rtk 25% menos para ler',
      'Ler uma página web html-to-markdown 42% mais barata com ressalva',
      'Ler uma pasta inteira Sem instalar nada nenhuma testada economiza com clareza',
    ])
  })

  test('keep everything that limits them in the page, one click away', () => {
    const html = drawn('/best')
    expect(html).not.toMatch(/<details[^>]* open/)
    const text = read(html)
    for (const words of [
      'Job: Read the history of a project',
      'The text alone loses 12 of 1,568 link addresses and 4 of 48 titles.',
      'Missing first: Your yes to this loss. Nothing calls it by itself.',
      'Questions passed: 4 of 11',
      'Tested: html-to-markdown 1.0.0',
      'Without installing: `one line of Perl`: 46% cheaper, loses 4 of 48 titles',
      'Do not use Three: 99% more expensive.',
      'without it 100% Three 199%',
      'It hands over everything.',
      'Tested: Three 3.1.4',
      '[Open the test: A folder](/ai/three/tests/whole.md)',
    ])
      expect(text).toContain(words)
  })

  test('say that nothing is proven while nothing is', () => {
    const [english, portuguese] = [
      'No tool clearly saves on a job yet.',
      'Nenhuma ferramenta economiza com clareza numa tarefa ainda.',
    ]
    expect(read(drawn('/best'))).not.toContain(english)
    expect(read(drawn('/best', { proven: false }))).toContain(english)
    expect(read(drawn('/pt-br/best', { proven: false, avoid: [] }))).toContain(portuguese)
  })
})

describe('a tool that costs more', () => {
  test('is named once, with the test that says so, and only while that is proven', () => {
    const dearer = best()?.dearer ?? []
    expect(new Set(dearer.map(({ tool }) => tool)).size).toBe(dearer.length)
    for (const { tool, change, test: from } of dearer) {
      if (!from) continue
      const id = from.href.split('/').at(-1) ?? ''
      const meta = evalList().find((one) => one.id === id)
      const answer = briefScoreOf(id, tool)?.answer ?? (meta && answerOfSide(meta, tool))
      expect([tool, answer?.main, answer?.proven]).toEqual([tool, 'price', true])
      expect(Math.abs((answer?.change ?? 0) - change)).toBeLessThan(0.1)
      expect(change).toBeGreaterThan(0)
    }
  })
})

describe('the name of a job in a list', () => {
  test('has at most four words in both languages', () => {
    const long = Object.keys(JOB_WORDS).flatMap((id) =>
      languages.map((language) => listedJob(id)[language.id]).filter((name) => name.split(' ').length > 4),
    )
    expect(long).toEqual([])
  })
})

describe('the badge of a loss', () => {
  test('names the first thing that is lost, and that there is more', () => {
    expect(lossBadge('en', [TITLES])).toBe('loses 4 of 48 titles')
    expect(lossBadge('en', [LINKS, TITLES])).toBe('loses 12 of 1,568 links and more')
    expect(lossBadge('pt-br', [LINKS, TITLES])).toBe('perde 12 de 1.568 links e mais')
  })

  test('keeps the name of a thing that has no translation, and warns also where nothing is named', () => {
    expect(lossBadge('en', [{ kind: 'odd things', lost: 1, of: 2 }])).toBe('loses 1 of 2 odd things')
    expect(lossBadge('en', [])).toBe('with a catch')
    expect(lossBadge('pt-br', [])).toBe('com ressalva')
  })
})

describe('what a proven tool saves', () => {
  test('is called cheaper only where the price of whole jobs was measured', () => {
    expect(savedWords('en', COST, -12)).toBe('12% cheaper')
    expect(savedWords('pt-br', COST, -12)).toBe('12% mais barata')
  })

  test('is less to read where only the text was measured', () => {
    expect(savedWords('en', 'tokens', -12)).toBe('12% less to read')
    expect(savedWords('pt-br', 'tokens', -12)).toBe('12% menos para ler')
  })
})
