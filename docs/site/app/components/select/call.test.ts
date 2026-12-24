import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { createElement, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { CALLS, type Call } from '../../../src/data/select.ts'
import { choice, tableOf } from '../../../src/machine/invented-best.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { trial } from '../../../src/machine/trial.ts'
import { best, choiceRows } from '../best/data.server.ts'
import { QUESTIONS } from '../best/words.ts'
import { displayTool } from '../bench.tsx'
import { BECAUSE, callOf, EVERY, USE } from './call-words.ts'
import { ProgramCall, ToolCall } from './call.tsx'
import { ofTool, select, selectOf, type OfTool, type Select } from './data.server.ts'

const read = (page: string, part: ReactElement): string =>
  toMarkdown(
    `<main>${renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, part))}</main>`,
    () => [],
  )

const named = {
  reason: 'named-loss',
  state: 'named_loss',
  loss: { words: 'titles', parts: [{ kind: 'titles', lost: 4, of: 48 }] },
  saving: { test: 'work-pages', change_pct: -42, examples: 11 },
} as const

const TABLE = tableOf(
  [
    choice('esbuild-minify', 'read a JavaScript file', 'minify', 'esbuild', {
      reason: 'proven',
      state: 'on',
    }),
    choice('toon-json', 'read a JSON file', 'toon', 'toon', { reason: 'simpler-way', behind: 'jq-compact' }),
    choice('rtk-wc', 'count lines', 'rtk', 'rtk', { reason: 'proven', state: 'on' }),
    choice('rtk-grep', 'search in files', 'rtk', 'rtk', { reason: 'no-saving' }),
    choice('html-to-markdown', 'read a web page', 'html2markdown', 'html-to-markdown', named),
    choice('yek', 'read a folder', 'yek', 'yek', { change_pct: -16 }),
    choice('caveman', 'answer in few words', 'caveman', 'caveman', { reason: 'no-saving' }),
    choice('graph-a', 'ask about code', 'graph', 'graphify', { reason: 'too-few' }),
    choice('graph-b', 'find a caller', 'graph', 'graphify', { reason: 'no-quality' }),
  ],
  [],
  [
    choice('work-toon', 'read a JSON file, pasted', 'compact-json', 'jq', { reason: 'proven', state: 'on' }),
    choice('work-js', 'read a JavaScript file, pasted', 'minify', 'esbuild', named),
    choice('work-pages', 'read a web page, pasted', 'markdown', 'comby', named),
  ],
)

const call = (tool: string, id: string, side: string, typed?: string): Call => ({
  call: `${tool}.${id}`,
  tool,
  typed,
  test: id,
  side,
})

const KNOWN: Call[] = [
  call('esbuild', 'esbuild-minify', 'minify', 'cat a.js'),
  call('toon', 'toon-json', 'toon', 'cat a.json'),
  call('rtk', 'rtk-wc', 'rtk', 'wc -l'),
  call('rtk', 'rtk-grep', 'rtk', 'grep'),
  call('html-to-markdown', 'html-to-markdown', 'html2markdown', 'cat a.html'),
  call('yek', 'yek', 'yek', 'cat folder'),
  call('caveman', 'caveman', 'caveman'),
  { call: 'caveman.other', tool: 'caveman' },
  call('graphify', 'graph-a', 'graph', 'ask'),
  call('graphify', 'graph-b', 'graph', 'callers'),
  { call: 'comby.swap', tool: 'comby', typed: 'sed' },
  { call: 'ponytail.lazy', tool: 'ponytail' },
]

const { begin, end } = trial({ 'results/best.json': JSON.stringify(TABLE) })
let found: Omit<Select, 'questions' | 'near' | 'most'>
beforeAll(() => {
  begin()
  found = selectOf(KNOWN, choiceRows(), best()?.pasted)
})
afterAll(end)

const at = (tool: string, page: string): string =>
  read(page, createElement(ToolCall, { of: ofTool(tool, found) }))

/** What stands for each tool with the data of the site, where a decision is published. */
function published(): OfTool[] {
  end()
  const today = select()
  begin()
  const tools = new Set([...CALLS.flatMap(({ tool }) => tool ?? []), 'comby', 'codemod', 'yek', 'graphify'])
  return today ? [...tools].map((tool) => ofTool(tool, today)) : []
}

describe('the call to our own program under a result', () => {
  test.each<[tool: string, kind: string, en: string, pt: string]>([
    ['rtk', 'wins', 'calls rtk only for `wc -l`, where it wins.', 'só chama rtk em `wc -l`, onde ganha.'],
    ['jq', 'wins', 'calls jq for pasted JSON data, where it wins.', 'chama jq com JSON colado, onde ganha.'],
    [
      'esbuild',
      'wins',
      'calls esbuild only for `cat a.js`, where it wins. It asks you first for pasted JavaScript code.',
      'só chama esbuild em `cat a.js`, onde ganha. Ele pergunta antes com código JavaScript colado.',
    ],
    [
      'html-to-markdown',
      'asks',
      'asks you before it calls html-to-markdown, because something gets lost.',
      'pergunta antes de chamar html-to-markdown, porque algo se perde.',
    ],
    [
      'comby',
      'asks',
      'asks you before it calls comby for pasted web pages, because something gets lost.',
      'pergunta antes de chamar comby com páginas web coladas, porque algo se perde.',
    ],
    [
      'yek',
      'waits',
      'does not call yek yet: the last proof is missing, a test with whole jobs.',
      'ainda não chama yek: falta a última prova, um teste com tarefas inteiras.',
    ],
    [
      'caveman',
      'off',
      'leaves caveman off, because no saving is proven.',
      'deixa caveman de fora, porque nenhuma economia está comprovada.',
    ],
    [
      'graphify',
      'off',
      'leaves Graphify off, because no call has passed every question.',
      'deixa Graphify de fora, porque nenhuma chamada passou em todas as perguntas.',
    ],
    [
      'ponytail',
      'off',
      'leaves ponytail off, because there is no test yet.',
      'deixa ponytail de fora, porque ainda não há teste.',
    ],
    ['difftastic', 'off', 'does not call difftastic yet.', 'ainda não chama difftastic.'],
  ])('says for %s what the list of decisions says, in both languages', (tool, kind, en, pt) => {
    const said = callOf(ofTool(tool, found))
    expect(said).toMatchObject({ kind, sentence: { en: `${PROGRAM} ${en}`, 'pt-br': `O ${PROGRAM} ${pt}` } })
  })

  test('has one filled button for every tool, to the page of our program in the same language', () => {
    for (const tool of ['rtk', 'caveman', 'yek']) {
      expect(at(tool, `/ai/${tool}`)).toContain(`[${USE.en}](${PROGRAM_PAGE}.md)`)
      expect(at(tool, `/pt-br/ai/${tool}`)).toContain(`[${USE['pt-br']}](/pt-br${PROGRAM_PAGE}.md)`)
    }
  })

  test('says nothing about a tool before the benchmark has chosen', () => {
    expect(read('/ai/rtk', createElement(ToolCall, { of: undefined }))).not.toContain(PROGRAM)
  })

  test('has one sentence for a page without a tool, and room for one more line', () => {
    const text = read('/pt-br/how', createElement(ProgramCall, null, 'Mais uma linha.'))
    expect(text).toContain(EVERY['pt-br'])
    expect(text).toContain('Mais uma linha.')
    expect(text).toContain(`[${USE['pt-br']}](/pt-br${PROGRAM_PAGE}.md)`)
  })

  test('knows why for every question that can say no', () => {
    const never = new Set(['candidate', 'named-loss'])
    expect(Object.keys(QUESTIONS).filter((reason) => !never.has(reason) && !BECAUSE[reason])).toEqual([])
  })
})

describe('the call for every tool of the published list', () => {
  test('says that it calls a tool exactly when a call of it is on, and then where', () => {
    for (const of of published()) {
      const { kind, sentence } = callOf(of)
      const on = of.counts.on + of.pasted.filter(({ standing }) => standing === 'on').length
      expect([of.tool, kind === 'wins']).toEqual([of.tool, on > 0])
      for (const { en } of of.typed.on) expect(sentence.en).toContain(`\`${en}\``)
      for (const words of [sentence.en, sentence['pt-br']]) {
        expect(words).toContain(displayTool(of.tool))
        expect(words).toMatch(/^(O )?\S+ .+\.$/)
      }
      expect(sentence.en).not.toBe(sentence['pt-br'])
    }
  })
})
