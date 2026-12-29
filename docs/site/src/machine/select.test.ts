import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { homeData } from '../../app/components/home/data.server.ts'
import { displayTool } from '../../app/components/bench.tsx'
import { select } from '../../app/components/select/data.server.ts'
import { callOfTool } from '../../app/components/select/tool-call.server.ts'
import {
  countSaid,
  countsSaid,
  DOES,
  NOT_PUBLIC,
  NOT_RELEASED,
  whereSaid,
} from '../../app/components/select/words.ts'
import { loader } from '../../app/routes/select.tsx'
import { PROGRAM, PROGRAM_PAGE } from '../data/program.ts'
import { CALLS, TABLE_AT } from '../data/select-calls.server.ts'
import { INSTALL_LINE, installScript, SOURCE } from '../data/select.ts'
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
    expect(counts.all).toBe(CALLS.length)
    for (const { id, prefix } of languages)
      for (const file of ['/llms.txt', '/llms-full.txt']) {
        const said = text(`${prefix}${file}`)
        expect(said).toContain(DOES[id])
        expect(said).toContain(`## ${PROGRAM}, `)
        expect(said).toContain(`: ${countsSaid(id, counts)}.`)
        expect(said).toContain(TABLE_AT)
        expect(said).toContain(`(${full(`${prefix}${PROGRAM_PAGE}.md`)})`)
      }
  })

  test('names each call with its reason, in a line for each reason', () => {
    for (const { id, prefix } of languages) {
      const map = text(`${prefix}/llms.txt`)
      for (const { name, standing, reason, said } of CALLS) {
        const many = CALLS.filter((one) => one.standing === standing && one.reason === reason).length
        const line = `- ${countSaid(id, standing, many)} (${said[id]}): `
        const found = map.split('\n').find((one) => one.startsWith(line))
        expect([name[id], found]).toEqual([name[id], expect.stringContaining(name[id])])
      }
    }
  })

  test('has the change of a call that is not off, where the benchmark has its result', () => {
    const rows = select()?.rows ?? []
    const known = rows.filter(({ brief, standing }) => brief && standing !== 'off')
    expect(known.length).toBeGreaterThan(0)
    for (const { name, ours, brief } of known)
      expect(text('/llms.txt')).toContain(
        `${name.en}${ours ? ', ours' : ''} (${brief?.number.en} ${brief?.of.en})`,
      )
    const most = select()?.most
    expect(text('/llms.txt').includes('without a loss take at most')).toBe(most !== undefined)
  })

  test('stands after the choices, and says where one gets it today', () => {
    for (const { id, prefix } of languages) {
      const map = text(`${prefix}/llms.txt`)
      expect(map.indexOf(DOES[id])).toBeGreaterThan(map.indexOf(full(`${prefix}/best.md`)))
      expect(map).toContain(whereSaid(id, SOURCE))
      expect(map.includes(INSTALL_LINE)).toBe(SOURCE.released)
    }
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
    const tools = new Set(CALLS.flatMap(({ tool }) => tool ?? []))
    for (const tool of tools) expect(callOfTool(tool)?.title.en).toContain(displayTool(tool))
    expect(callOfTool('a-tool-that-nobody-knows')?.why).toBeUndefined()
  })
})

describe('where one gets our own tool', () => {
  const repository = 'https://github.com/example/our-tool'

  test('is nowhere as long as nobody else can read its code', () => {
    expect(whereSaid('en', { repository: '', released: false })).toBe(NOT_PUBLIC.en)
  })

  test('is its code with the way to build it, before the first release', () => {
    const { soon, today } = NOT_RELEASED
    expect(whereSaid('en', { repository, released: false })).toBe(
      `Code: ${repository}. ${soon.en} ${today.en}`,
    )
    expect(whereSaid('pt-br', { repository, released: false })).toBe(
      `Código: ${repository}. ${soon['pt-br']} ${today['pt-br']}`,
    )
  })

  test('is its code with the line that installs it, after the first release', () => {
    expect(INSTALL_LINE).toBe('curl -fsSL https://setsuzoku.versatile.sh | sh')
    expect(installScript(repository)).toBe(
      'https://raw.githubusercontent.com/example/our-tool/main/install.sh',
    )
    expect(whereSaid('en', { repository, released: true })).toBe(
      `Code: ${repository}. To install it: \`${INSTALL_LINE}\`.`,
    )
    expect(whereSaid('pt-br', { repository, released: true })).toBe(
      `Código: ${repository}. Para instalar: \`${INSTALL_LINE}\`.`,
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
    expect(callOfTool('rtk')).toBeUndefined()
    expect(homeData().ours).toBeUndefined()
    expect(text('/llms.txt')).not.toContain(DOES.en)
  })
})
