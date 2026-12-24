import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { homeData } from '../../app/components/home/data.server.ts'
import { select, selectOfTool } from '../../app/components/select/data.server.ts'
import { DOES, lineWords, NOT_PUBLIC, saidOf, whereSaid } from '../../app/components/select/words.ts'
import { loader } from '../../app/routes/select.tsx'
import { PROGRAM, PROGRAM_PAGE } from '../data/program.ts'
import { CALLS, installLine, REPOSITORY } from '../data/select.ts'
import { languages } from '../languages.ts'
import { dataOf } from './address.ts'
import { fileAt } from './files.server.ts'
import { choice, tableOf, way } from './invented-best.ts'
import { full } from './origin.ts'
import { pages, sitemap } from './pages.server.ts'
import { trial } from './trial.ts'

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const TABLE = tableOf(
  [
    choice('esbuild-minify', 'read a JavaScript file', 'minify', 'esbuild', { reason: 'no-quality' }),
    choice('rtk-wc', 'count lines', 'rtk', 'rtk', { change_pct: -36 }),
    choice('html-to-markdown', 'read a web page', 'html2markdown', 'html-to-markdown', {
      reason: 'named-loss',
      state: 'named_loss',
      loss: { words: 'titles', parts: [{ kind: 'titles', lost: 4, of: 48 }] },
      saving: { test: 'work-pages', change_pct: -42, examples: 11 },
    }),
  ],
  [way('rtk-wc', 'count lines', 'expert-flags', 'wc -l < file', { change_pct: -28 })],
)

const text = (path: string): string => fileAt(path)?.body ?? ''

/** What the page answers with, for a part of it that is asked for. */
function refused(part?: string): unknown {
  try {
    return loader({ params: { part } })
  } catch (thrown) {
    return thrown
  }
}

describe('what programs read about our own tool', () => {
  const { begin, end } = trial({ 'results/best.json': JSON.stringify(TABLE) })
  beforeAll(begin)
  afterAll(end)

  test('is the sentence and the counts of its page, in the short and the long text of every language', () => {
    const counts = select()?.counts
    if (!counts) throw new Error('nothing is chosen')
    expect(counts).toMatchObject({ all: CALLS.length, on: 0, asks: 1, waits: 2 })
    for (const { id, prefix } of languages)
      for (const file of ['/llms.txt', '/llms-full.txt']) {
        const said = text(`${prefix}${file}`)
        expect(said).toContain(DOES[id])
        expect(said).toContain(`## ${PROGRAM}, `)
        for (const standing of saidOf(counts))
          expect(said).toContain(`\n- ${lineWords(id, standing, counts[standing]).what}`)
        expect(said).toContain(`(${full(`${prefix}${PROGRAM_PAGE}.md`)})`)
      }
  })

  test('names each call with what is typed, where it would go and the change', () => {
    const map = text('/llms.txt')
    expect(map).toContain('`wc -l`: rtk (36% less to read); `wc -l`: wc -l < file (28% less to read).')
    expect(map).toContain('`cat file.html`: html-to-markdown (42% cheaper whole jobs).')
    expect(map).toContain('off, something is lost: esbuild: cat file.js.')
    const most = select()?.most
    expect(map.includes('without a loss take at most')).toBe(most !== undefined)
  })

  test('stands after the choices, and tells nobody to install what is not public', () => {
    const map = text('/llms.txt')
    const at = map.indexOf(DOES.en)
    expect(at).toBeGreaterThan(map.indexOf(full('/best.md')))
    expect(map.includes(NOT_PUBLIC.en)).toBe(REPOSITORY === '')
    expect(map.includes('cargo install')).toBe(REPOSITORY !== '')
  })

  test('leads to a page of its own, with the choices as its data', () => {
    expect(pages()).toContain(PROGRAM_PAGE)
    expect(sitemap()).toContain(`<loc>${full(`/pt-br${PROGRAM_PAGE}`)}</loc>`)
    expect(dataOf(`/pt-br${PROGRAM_PAGE}`)).toBe('/data/v1/best.json')
  })

  test('has an address for each part but the first, and none for a part that does not exist', () => {
    expect(refused()).toMatchObject({ part: undefined })
    expect(refused('install')).toMatchObject({ part: 'install' })
    for (const part of ['how', 'nothing']) expect(refused(part)).toMatchObject({ init: { status: 404 } })
  })

  test('is the same on the home and in the line about a tool', () => {
    expect(homeData().ours?.counts).toEqual(select()?.counts)
    expect(selectOfTool('html-to-markdown')).toMatchObject({ counts: { all: 1, asks: 1 }, sessions: false })
    expect(selectOfTool('rtk')?.typed.waits.map(({ en }) => en)).toEqual(['wc -l'])
    expect(selectOfTool('caveman')).toMatchObject({ sessions: true })
    expect(selectOfTool('a-tool-that-nobody-knows')).toMatchObject({ counts: { all: 0 } })
  })
})

describe('where one gets our own tool', () => {
  test('is nowhere yet, or its address with the line that installs it', () => {
    expect(whereSaid('en', '')).toBe(NOT_PUBLIC.en)
    const address = 'https://example.com/our-tool'
    expect(whereSaid('en', address)).toBe(`Code: ${address}. To install it: \`${installLine(address)}\`.`)
    expect(whereSaid('pt-br', address)).toBe(
      `Código: ${address}. Para instalar: \`${installLine(address)}\`.`,
    )
  })
})

describe('before the benchmark has chosen', () => {
  const { begin, end } = trial({})
  beforeAll(begin)
  afterAll(end)

  test('our own tool has no page, no counts and no line anywhere', () => {
    expect(refused()).toMatchObject({ init: { status: 404 } })
    expect(pages()).not.toContain(PROGRAM_PAGE)
    expect(select()).toBeUndefined()
    expect(selectOfTool('rtk')).toBeUndefined()
    expect(homeData().ours).toBeUndefined()
    expect(text('/llms.txt')).not.toContain(DOES.en)
  })
})
