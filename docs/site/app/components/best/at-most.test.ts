import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { AtMost } from './at-most.tsx'
import type { Limit } from './data.server.ts'
import { atMost } from './words.ts'

const usual: Limit['rows'][number] = {
  test: 'usual',
  usual: true,
  jobs: 'any',
  name: { en: 'Usual jobs', 'pt-br': 'Tarefas comuns' },
  sessions: 4,
  read: 40.4,
  most: 2,
  without: [
    { command: 'cat', share: 21.8 },
    { command: 'sed', share: 14.8 },
  ],
}
const LIMIT: Limit = {
  usual,
  rows: [
    usual,
    { ...usual, test: 'made', name: { en: 'Made for one', 'pt-br': 'Feitas para um' }, most: 8.25 },
  ],
  counted: 'https://example.com/counted',
}

const drawn = (page: string): string =>
  renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, createElement(AtMost, LIMIT)))

/** The reason in both languages when these commands print most of what has no shorter way. */
const because = (...commands: string[]): string[] => {
  const without = commands.map((command) => ({ command, share: 9 }))
  return (['en', 'pt-br'] as const).map((language) => atMost(language, { ...usual, without }).because)
}

describe('how much a whole job can save at most', () => {
  test('reads the same as Markdown: the number, the reason, every recording and what follows', () => {
    expect(toMarkdown(`<main>${drawn('/best')}</main>`, () => [])).toContain(
      [
        '2.0% is the most that all shorter ways without a loss, together, can take off the price of a usual job with Claude.',
        'What Claude reads is 40% of that price: up to 22% through `cat` and up to 15% through `sed`. They read files, and we know no shorter way for them that keeps everything.',
        '| Of the price of one job | Claude reads | Saved at most |\n| --- | --- | --- |\n| Usual jobs | 40.4% | 2.0% |\n| Made for one | 40.4% | 8.3% |',
        'Whoever promises more than that for a whole job has to show it in whole jobs.',
        '[How we counted](https://example.com/counted)',
      ].join('\n\n'),
    )
    expect(toMarkdown(`<main>${drawn('/pt-br/best')}</main>`, () => [])).toContain(
      '| Do preço de uma tarefa | O Claude lê | Poupa no máximo |\n| --- | --- | --- |\n| Tarefas comuns | 40,4% | 2,0% |',
    )
  })

  test('shows where the price of a usual job goes, only when it was counted', () => {
    const parts = { read: 40.4, written: 25.5, beginning: 23.1, reasoning: 11 }
    const html = renderToStaticMarkup(
      createElement(
        MemoryRouter,
        { initialEntries: ['/best'] },
        createElement(AtMost, { ...LIMIT, usual: { ...usual, parts } }),
      ),
    )
    const said = toMarkdown(`<main>${html}</main>`, () => [])
    expect(said).toContain('Where the price of a usual job goes')
    for (const line of [
      '40.4% Claude reads',
      '25.5% Claude writes',
      '23.1% The beginning',
      '11.0% Reasoning',
    ])
      expect(said).toContain(line)
    expect(drawn('/best')).not.toContain('price-bar')
  })

  test('names the commands without a shorter way, and speaks of files only where they read files', () => {
    expect(because('sed')).toEqual([
      'What Claude reads is 40% of that price: up to 9% through `sed`. It reads files, and we know no shorter way for it that keeps everything.',
      'O que o Claude lê é 40% desse preço: até 9% pelo `sed`. Ele lê arquivos, e não conhecemos um jeito mais curto para ele que guarde tudo.',
    ])
    expect(because('grep', 'cat')).toEqual([
      'What Claude reads is 40% of that price: up to 9% through `grep` and up to 9% through `cat`. We know no shorter way for them that keeps everything.',
      'O que o Claude lê é 40% desse preço: até 9% pelo `grep` e até 9% pelo `cat`. Não conhecemos um jeito mais curto para eles que guarde tudo.',
    ])
  })

  test('draws its bars on one scale, where the whole width is the whole price, and judges no number', () => {
    const html = drawn('/best')
    expect([...html.matchAll(/--share:([\d.]+%)/g)].map(([, share]) => share)).toEqual([
      '40.4%',
      '2%',
      '40.4%',
      '8.25%',
    ])
    expect(html).not.toMatch(/data-tone|k-state|k-words/)
  })
})
