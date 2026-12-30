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

const drawn = (page: string, limit = LIMIT): string =>
  renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [page] }, createElement(AtMost, limit)))

/** The same as Markdown, with other numbers for usual jobs. */
const written = (page: string, more: Partial<Limit['usual']>): string =>
  toMarkdown(`<main>${drawn(page, { ...LIMIT, usual: { ...usual, ...more } })}</main>`, () => [])

/** The reason in both languages when these commands print most of what has no shorter way. */
const because = (...commands: string[]): string[] => {
  const without = commands.map((command) => ({ command, share: 9 }))
  return (['en', 'pt-br'] as const).map((language) => atMost(language, { ...usual, without }).because)
}

describe('how much a whole job can save at most', () => {
  test('is one number at first sight, with the reason, every recording and what follows one click away', () => {
    const html = drawn('/best')
    expect(html).not.toMatch(/<details[^>]* open/)
    expect(html.replace(/<details[^]*<\/details>/, '')).not.toContain('That is all shorter ways')
    expect(toMarkdown(`<main>${html}</main>`, () => [])).toContain(
      [
        '2.0% is the most that shorter commands save without a loss.',
        '**Why so little**',
        'That is all shorter ways without a loss, together, of the price of a usual job.',
        'What Claude reads is 40% of that price: up to 22% through `cat` and up to 15% through `sed`. They read files, and we know no shorter way for them that keeps everything.',
        '| Of the price of one job | Claude reads | Saved at most |\n| --- | --- | --- |\n| Usual jobs | 40.4% | 2.0% |\n| Made for one | 40.4% | 8.3% |',
        'Whoever promises more than that for a whole job has to show it in whole jobs. [How we counted](https://example.com/counted)',
      ].join('\n\n'),
    )
    expect(toMarkdown(`<main>${drawn('/pt-br/best')}</main>`, () => [])).toContain(
      '| Do preço de uma tarefa | O Claude lê | Poupa no máximo |\n| --- | --- | --- |\n| Tarefas comuns | 40,4% | 2,0% |',
    )
  })

  test('shows where the price of a usual job goes, only when it was counted', () => {
    const parts = { read: 40.4, written: 25.5, beginning: 23.1, reasoning: 11 }
    const said = written('/best', { parts })
    expect(said).toContain('Where the price goes')
    expect(said).toContain('A tool that shortens what commands print reaches only the first part.')
    for (const line of [
      '40.4% Claude reads',
      '25.5% Claude writes',
      '23.1% The beginning',
      '11.0% Reasoning',
    ])
      expect(said).toContain(line)
    for (const line of ['Claude reads: files and what commands print', 'The beginning: rules, tools'])
      expect(said).toContain(line)
    for (const words of ['price-bar', 'Where the price goes', 'the first part'])
      expect(drawn('/best')).not.toContain(words)
  })

  describe('when the beginning is the largest part of the price', () => {
    const parts = { read: 26, written: 17, beginning: 49.3, reasoning: 7.7 }
    const soonAfter = {
      most: 2,
      parts: { read: 39, written: 26, beginning: 23.3, reasoning: 11.7 },
    }

    test('says first what it is, in words where it is a half', () => {
      expect(atMost('en', { ...usual, read: 26, parts }).because).toStartWith(
        'Half of that price is what Claude Code sends before it starts: its rules, its tools and your request. What Claude reads is 26%: up to ',
      )
      expect(atMost('pt-br', { ...usual, read: 26, parts }).because).toStartWith(
        'Metade desse preço é o que o Claude Code manda antes de começar: as regras e as ferramentas dele e o seu pedido. O que o Claude lê é 26%: até ',
      )
      expect(atMost('en', { ...usual, parts: { ...parts, beginning: 43 } }).because).toStartWith(
        '43% of that',
      )
      expect(atMost('en', { ...usual, parts: { ...parts, beginning: 25 } }).because).toStartWith(
        'What Claude',
      )
    })

    test('says behind the click how small it is soon after another session', () => {
      expect(written('/best', { parts, soonAfter })).toContain(
        '23.3% within an hour of another session in the same folder',
      )
      expect(written('/pt-br/best', { parts, soonAfter })).toContain(
        '23,3% até uma hora depois de outra sessão na mesma pasta',
      )
      expect(written('/best', { parts })).not.toContain('another session')
      expect(atMost('en', { ...usual, parts, soonAfter }).soon).toBe(
        'With a subscription, what Claude Code sends before it starts is 23.3% of the price within an hour of another session in the same folder.',
      )
      expect(atMost('en', usual).soon).toBe('')
    })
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
    expect(html).not.toMatch(/data-tone="(?!block|pigment)|k-state|k-words/)
  })
})
