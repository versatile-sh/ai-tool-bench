import { describe, expect, test } from 'bun:test'
import { createElement, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { PROGRAM, PROGRAM_ID, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { CALLS, type Call } from '../../../src/data/select-calls.server.ts'
import { WHYS } from '../../../src/data/select-names.ts'
import type { Standing } from '../../../src/data/select.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { displayTool } from '../bench.tsx'
import { EVERY, USE } from './call-words.ts'
import { SWITCH, USE_VXC, VXC_INSTALL, VXC_SITE } from '../vxc/words.ts'
import { ProgramCall, ToolCall, VxcCall } from './call.tsx'
import { selectOf, type Select } from './data.server.ts'
import { callOf } from './tool-call.server.ts'

const read = (page: string, part: ReactElement): string =>
  toMarkdown(
    `<main>${renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, part))}</main>`,
    () => [],
  )

const WHY = new Map(Object.values(WHYS).map((why) => [why.reason, why]))

/** One call as the table of our program gives it: `place` is a command, a pasted text or the question that it answers. */
function call(tool: string, standing: Standing, reason: string, place: Partial<Call> = {}): Call {
  const why = WHY.get(reason)
  if (!why) throw new Error(`no words for ${reason}`)
  const id = `${tool}.${place.typed ?? place.test ?? reason}`
  const name = { en: `${tool} for ${id}`, 'pt-br': `${tool} para ${id}` }
  return { id, name, tool, standing, counted: true, ...why, ...place }
}

const pasted = (text: string): Partial<Call> => ({
  pasted: true,
  test: text,
  name: { en: `pasted ${text}`, 'pt-br': `${text} colado` },
})
const asked = (question: string): Partial<Call> => ({
  test: question,
  name: { en: `Graphify for "${question}"`, 'pt-br': `Graphify para "${question}"` },
})

const KNOWN: Call[] = [
  call('esbuild', 'on', 'proven', { typed: 'cat a.js' }),
  call('esbuild', 'asks', 'named-loss', pasted('code')),
  call('jq', 'on', 'proven', pasted('data')),
  call('jq', 'waits', 'candidate', { typed: 'cat a.json' }),
  call('ast-grep', 'on', 'proven', { typed: 'cat a.py' }),
  call('toon', 'off', 'simpler-way', { typed: 'cat a.json' }),
  call('rtk', 'on', 'proven', { typed: 'wc -l' }),
  call('rtk', 'off', 'no-saving', { typed: 'grep' }),
  call('rtk', 'off', 'no-quality', { typed: 'ls' }),
  call('rtk', 'off', 'no-quality', { typed: 'find' }),
  call('html-to-markdown', 'asks', 'named-loss', { typed: 'cat a.html' }),
  call('comby', 'asks', 'named-loss', pasted('page')),
  call('comby', 'off', 'no-test', { typed: 'sed' }),
  call('yek', 'waits', 'candidate', { typed: 'cat folder' }),
  call('caveman', 'off', 'no-saving'),
  call('caveman', 'off', 'no-test'),
  call('graphify', 'waits', 'own-way', asked('who reaches this?')),
  call('graphify', 'off', 'no-saving', asked('who calls this?')),
  call('codemod', 'off', 'too-few', { typed: 'one' }),
  call('codemod', 'off', 'no-quality', { typed: 'two' }),
  call('codemod', 'off', 'no-quality', { typed: 'three' }),
  call('ponytail', 'off', 'no-test'),
]

const found: Pick<Select, 'rows'> = selectOf(KNOWN, new Map())

const at = (tool: string, page: string): string =>
  read(page, createElement(ToolCall, { of: callOf(tool, found) }))

describe('the call to our own program on the page of a tool', () => {
  test.each<[tool: string, en: [title: string, why?: string], pt: [title: string, why?: string]]>([
    [
      'rtk',
      [
        'Setsuzoku calls rtk only for `wc -l`, where it wins.',
        'It stays off for 3 other commands, mainly because something gets lost.',
      ],
      [
        'O Setsuzoku só chama o rtk em `wc -l`, onde ganha.',
        'O rtk fica de fora em 3 outros comandos, principalmente porque algo se perde.',
      ],
    ],
    [
      'jq',
      [
        'Setsuzoku calls jq only for pasted data, where it wins.',
        'Not yet for `cat a.json`: its output is shorter, and a whole job with it is not tested yet.',
      ],
      [
        'O Setsuzoku só chama o jq com data colado, onde ganha.',
        'Em `cat a.json`, ainda não: a saída fica mais curta, e uma tarefa inteira com ela ainda não foi testada.',
      ],
    ],
    [
      'ast-grep',
      ['Setsuzoku calls ast-grep for `cat a.py`, where it wins.'],
      ['O Setsuzoku chama o ast-grep em `cat a.py`, onde ganha.'],
    ],
    [
      'esbuild',
      [
        'Setsuzoku calls esbuild only for `cat a.js`, where it wins.',
        'It asks you first for pasted code: whole jobs were cheaper and as good, but something gets lost.',
      ],
      [
        'O Setsuzoku só chama o esbuild em `cat a.js`, onde ganha.',
        'Com code colado, pergunta antes: as tarefas inteiras saíram mais baratas e tão certas quanto antes, mas algo se perde.',
      ],
    ],
    [
      'html-to-markdown',
      [
        'Setsuzoku asks you before it calls html-to-markdown.',
        'Whole jobs were cheaper and as good, but something gets lost.',
      ],
      [
        'O Setsuzoku pergunta antes de chamar o html-to-markdown.',
        'As tarefas inteiras saíram mais baratas e tão certas quanto antes, mas algo se perde.',
      ],
    ],
    [
      'comby',
      [
        'Setsuzoku asks you before it calls comby for pasted page.',
        'Whole jobs were cheaper and as good, but something gets lost. It stays off for `sed`, because it is not tested yet.',
      ],
      [
        'O Setsuzoku pergunta antes de chamar o comby com page colado.',
        'As tarefas inteiras saíram mais baratas e tão certas quanto antes, mas algo se perde. O comby fica de fora em `sed`, porque ainda não há teste.',
      ],
    ],
    [
      'graphify',
      [
        'Setsuzoku does not call Graphify by itself yet.',
        'It won in our test, but whether Claude asks it at the right time is not tested yet; that test comes now.',
      ],
      [
        'O Setsuzoku ainda não chama o Graphify sozinho.',
        'Ganhou no nosso teste, mas falta testar se o Claude pergunta na hora certa; esse teste vem agora.',
      ],
    ],
    [
      'caveman',
      ['Setsuzoku does not call caveman.', 'There is no clear saving.'],
      ['O Setsuzoku não chama o caveman.', 'Não há economia clara.'],
    ],
    [
      'codemod',
      ['Setsuzoku does not call codemod.', 'The main reason: something gets lost.'],
      ['O Setsuzoku não chama o codemod.', 'O motivo principal: algo se perde.'],
    ],
    [
      'ponytail',
      ['Setsuzoku does not call ponytail yet.', 'It is not tested yet.'],
      ['O Setsuzoku ainda não chama o ponytail.', 'Ainda não há teste.'],
    ],
    [
      'difftastic',
      ['Setsuzoku does not call difftastic yet.'],
      ['O Setsuzoku ainda não chama o difftastic.'],
    ],
  ])('says for %s what it does and then why, in both languages', (tool, en, pt) => {
    const { title, why } = callOf(tool, found)
    expect([title.en, why?.en]).toEqual([en[0], en[1]])
    expect([title['pt-br'], why?.['pt-br']]).toEqual([pt[0], pt[1]])
  })

  test('names a question by its own words, without the name of the tool twice', () => {
    const rows = selectOf(
      [
        call('graphify', 'on', 'proven', asked('who reaches this?')),
        call('graphify', 'off', 'no-saving', asked('who calls this?')),
      ],
      new Map(),
    )
    expect(callOf('graphify', rows)).toEqual({
      title: {
        en: 'Setsuzoku calls Graphify only for "who reaches this?", where it wins.',
        'pt-br': 'O Setsuzoku só chama o Graphify para "who reaches this?", onde ganha.',
      },
      why: {
        en: 'It stays off for "who calls this?", because there is no clear saving.',
        'pt-br': 'O Graphify fica de fora para "who calls this?", porque não há economia clara.',
      },
    })
  })

  test('sets a command as code, and keeps the reason behind a click but in the page', () => {
    const card = createElement(ToolCall, { of: callOf('rtk', found) })
    const html = renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: ['/ai/rtk'] }, card))
    expect(html).toContain('calls rtk only for <code>wc -l</code>, where it wins.</p>')
    expect(html).toMatch(/<details class="k-fold"><summary>.*>Why<.*<p>It stays off for 3 other commands/)
    expect(at('rtk', '/ai/rtk')).toContain('It stays off for 3 other commands')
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

  test.each<[Standing, reason: string, en: string, pt: string]>([
    [
      'on',
      'proven',
      'calls Graphify for "why?", where it wins.',
      'chama o Graphify para "why?", onde ganha.',
    ],
    ['asks', 'named-loss', 'asks you before it calls Graphify.', 'pergunta antes de chamar o Graphify.'],
    ['waits', 'first-part', 'does not call Graphify by itself yet.', 'ainda não chama o Graphify sozinho.'],
    ['off', 'loses-in-whole-jobs', 'does not call Graphify.', 'não chama o Graphify.'],
  ])('follows the table when a call that answers questions is %s', (standing, reason, en, pt) => {
    const moved = selectOf([call('graphify', standing, reason, asked('why?'))], new Map())
    expect(callOf('graphify', moved).title).toEqual({
      en: `${PROGRAM} ${en}`,
      'pt-br': `O ${PROGRAM} ${pt}`,
    })
  })
})

describe('the call for every tool of the published list', () => {
  const today = selectOf(CALLS, new Map())
  const said = [...new Set(CALLS.flatMap(({ tool }) => tool ?? []))].map((tool) =>
    Object.assign({ tool, own: CALLS.filter((one) => one.tool === tool) }, callOf(tool, today)),
  )

  test('says that it calls a tool exactly when a call of it is on, and then where', () => {
    for (const { tool, own, title } of said) {
      const on = own.filter(({ standing }) => standing === 'on')
      expect([tool, title.en.includes('where it wins')]).toEqual([tool, on.length > 0])
      for (const { typed } of on) if (typed) expect(title.en).toContain(typed)
      expect(title.en).toContain(displayTool(tool))
      expect(title['pt-br']).toContain(displayTool(tool))
    }
  })

  test('says one thing in the title and another one under it, in few words and without numbers in brackets', () => {
    for (const { tool, title, why } of said)
      for (const [head, under] of [
        [title.en, why?.en],
        [title['pt-br'], why?.['pt-br']],
      ]) {
        expect([tool, head]).toEqual([tool, expect.stringMatching(/^(O )?Setsuzoku .+\.$/)])
        expect([tool, under]).toEqual([tool, expect.stringMatching(/^[A-ZÀ-Ú].+\.$/)])
        expect([tool, under]).not.toEqual([tool, expect.stringMatching(/Setsuzoku|\(\d/)])
        expect([tool, (under ?? '').length <= 240]).toEqual([tool, true])
      }
  })
})

test('the page about vxc leads to vxc, not to our program for AI tools', () => {
  for (const [page, language] of [
    ['/vxc', 'en'],
    ['/pt-br/vxc', 'pt-br'],
  ] as const) {
    const text = read(page, createElement(VxcCall))
    expect(text).toContain(SWITCH[language])
    expect(text).toContain(VXC_INSTALL)
    expect(text).toContain(`[${USE_VXC[language]}](${VXC_SITE})`)
    expect(text).not.toContain(PROGRAM)
  }
})

test('our own program never speaks of calling itself', () => {
  expect(callOf(PROGRAM_ID, { rows: [] })).toEqual({ title: EVERY })
})
