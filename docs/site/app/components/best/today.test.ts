import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { COST } from '../../../src/data/choices.ts'
import type { Words } from '../../../src/data/status.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import type { Today as Said } from './data.server.ts'
import { Today } from './today.tsx'
import { lossBadge, savedWords } from './words.ts'

const same = (text: string): Words => ({ en: text, 'pt-br': text })
const LINKS = { kind: 'link addresses', lost: 12, of: 1568 }
const TITLES = { kind: 'titles', lost: 4, of: 48 }

const SAID: Said = {
  proven: [
    {
      name: 'One',
      href: '/ai/one',
      job: { en: 'Count lines', 'pt-br': 'Contar linhas' },
      change: -36,
      metric: 'tokens',
    },
  ],
  offers: [
    {
      id: 'read a web page',
      kind: { en: 'Web pages', 'pt-br': 'Páginas web' },
      ways: [
        { name: same('Two'), href: '/ai/two', plain: false, change: -42, parts: [LINKS, TITLES] },
        {
          name: { en: 'a plain way', 'pt-br': 'um jeito simples' },
          plain: true,
          change: -46,
          parts: [TITLES],
        },
      ],
    },
  ],
  free: { typed: ['find', 'grep', 'wc -l', 'ls'], untried: true },
  dearer: [{ name: 'Three', href: '/ai/three', change: 99 }],
}

const read = (page: string, more: Partial<Said> = {}): string => {
  const card = createElement(Today, { ...SAID, ...more })
  const html = renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, card))
  return toMarkdown(`<main>${html}</main>`, () => [])
}

describe('what helps today', () => {
  test('is one line for each answer, with what speaks against it right behind it', () => {
    expect(read('/best')).toContain(
      [
        '- Count lines: [One](/ai/one.md) is proven: 36% less to read',
        '- Web pages: [Two](/ai/two.md) makes a job 42% cheaper, loses 12 of 1,568 links and more · A plain way makes a job 46% cheaper, loses 4 of 48 titles',
        '- Without installing: 4 shorter ways lose nothing: `find`, `grep`, `wc -l` and 1 more, not tried in whole jobs yet',
        '- Costs more: [Three](/ai/three.md) makes a whole job 99% more expensive',
      ].join('\n'),
    )
    expect(read('/pt-br/best')).toContain(
      [
        '- Contar linhas: [One](/pt-br/ai/one.md) está comprovada: 36% menos para ler',
        '- Páginas web: [Two](/pt-br/ai/two.md) deixa a tarefa 42% mais barata, perde 12 de 1.568 links e mais · Um jeito simples deixa a tarefa 46% mais barata, perde 4 de 48 títulos',
        '- Sem instalar nada: 4 jeitos mais curtos não perdem nada: `find`, `grep`, `wc -l` e mais 1, ainda sem tarefas inteiras',
        '- Encarece: [Three](/pt-br/ai/three.md) deixa a tarefa 99% mais cara',
      ].join('\n'),
    )
  })

  test('says that nothing is proven while nothing is, and has no line without an answer', () => {
    const nothing = { proven: [], offers: [], free: { typed: [], untried: false }, dearer: [] }
    expect(read('/best', nothing).trim().split('\n').at(-1)).toBe(
      '- Not proven yet: No tool is proven for a job.',
    )
    expect(read('/best', { free: { typed: ['find'], untried: false } })).toContain(
      '- Without installing: 1 shorter way loses nothing: `find`\n',
    )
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
