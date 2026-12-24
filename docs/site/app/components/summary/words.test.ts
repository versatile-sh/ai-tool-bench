import { describe, expect, test } from 'bun:test'
import { languages, type LanguageId } from '../../../src/languages.ts'
import type { Leave, Use } from './advice.ts'
import {
  eachWords,
  factsOf,
  leaveParts,
  movedWords,
  openParts,
  payParts,
  signed,
  type Part,
} from './words.ts'

const said = (parts: Part[]): string => parts.map(({ text }) => text).join('')
const use = (language: LanguageId, more: Partial<Use>) =>
  said(payParts(language, { kind: 'whole', jobs: ['read a web page'], change: -45, ...more }))
const open = (language: LanguageId) => said(openParts(language, { jobs: ['read a web page'], change: -13 }))
const leave = (language: LanguageId, one: Leave) => said(leaveParts(language, one, 'TOON'))

describe('when to use a tool', () => {
  test('names what a person does, and what a job costs then', () => {
    expect(use('en', {})).toBe('Use it to read a web page: each job is 45% cheaper.')
    expect(use('pt-br', {})).toBe('Use para ler uma página web: cada tarefa fica 45% mais barata.')
  })

  test('names a command by what one types', () => {
    const more = { kind: 'text' as const, jobs: ['count lines', 'find files'], change: -36 }
    expect(use('en', more)).toBe('Use it for wc -l and find: 36% less to read, and nothing is lost.')
    expect(use('pt-br', more)).toBe('Use com wc -l e find: 36% menos para ler, e nada se perde.')
  })

  test('says in one breath that something is cheaper and that more may fail', () => {
    expect(open('en')).toBe(
      'Still open when you read a web page: each job is 13% cheaper, but more may fail.',
    )
    expect(open('pt-br')).toBe(
      'Ainda em aberto para ler uma página web: cada tarefa fica 13% mais barata, mas pode haver mais falhas.',
    )
  })

  test('promises no more than a first part shows', () => {
    const first = { pairs: 5, of: 10 }
    expect(use('en', { first })).toBe(
      'So far it pays off to read a web page: each job is 45% cheaper. 5 of 10 pairs recorded.',
    )
  })

  test('names what goes missing', () => {
    const missing = { en: '2 of 9 links', 'pt-br': '2 de 9 links' }
    expect(use('en', { missing })).toEndWith('45% cheaper. Missing: 2 of 9 links.')
  })

  test('speaks of everyday jobs where a recording mixes them', () => {
    expect(use('en', { jobs: [] })).toStartWith('Use it for everyday jobs:')
    expect(use('pt-br', { jobs: [] })).toStartWith('Use em tarefas do dia a dia:')
  })
})

describe('when to leave a tool', () => {
  const name = { en: 'JSON without spaces', 'pt-br': 'JSON sem espaços' }
  const every: Leave[] = [
    { kind: 'dearer', jobs: ['read a whole folder'], change: 98 },
    { kind: 'longer', jobs: ['see what changed in a file'], change: 56 },
    { kind: 'loses', jobs: ['find files', 'list a folder'], change: -60 },
    { kind: 'simpler', name, better: true },
    { kind: 'simpler', name, better: false },
    { kind: 'nothing', pairs: 130 },
  ]

  test('says for which kind of work there is no saving, where another kind has one', () => {
    const when = { en: 'the AI works alone', 'pt-br': 'a IA trabalha sozinha' }
    const one: Leave = { kind: 'nothing', pairs: 65, when }
    expect(leave('en', one)).toBe('Leave it when the AI works alone: 65 pairs of jobs show no clear saving.')
    expect(leave('pt-br', one)).toBe(
      'Não use quando a IA trabalha sozinha: 65 pares de tarefas não mostram economia clara.',
    )
  })

  test('has a reason for each kind', () => {
    expect(every.map((one) => leave('en', one))).toEqual([
      'Leave it when you read a whole folder of code: each job is 98% more expensive.',
      'Leave it when you see what changed in a file: 56% more to read.',
      'Leave it for find and ls: facts get lost.',
      'Leave it when JSON without spaces is enough: that is cheaper still.',
      'Leave it when JSON without spaces is enough: TOON is not proven to be better.',
      'Leave it when you want to save money: 130 pairs of jobs show no clear saving.',
    ])
  })

  test('is one sentence in every language', () => {
    for (const { id } of languages)
      for (const one of every) expect(leave(id, one)).toMatch(/^\p{Lu}[^:]+: [^:]+\.$/u)
  })
})

describe('the numbers beside a bar', () => {
  test('carry their sign', () => {
    expect(['+2.1%', '\u22128%', '0%']).toEqual([2.1, -8, 0.01].map((change) => signed('en', change)))
  })

  test('say which way it went, and nothing where it did not move', () => {
    expect([-3, 3, 0.01].map((change) => movedWords('en', true, change))).toEqual([
      'cheaper',
      'more expensive',
      'the same',
    ])
    expect(movedWords('pt-br', false, -3)).toBe('menos para ler')
  })

  test('say what one job cost', () => {
    expect(eachWords('en', 0.138)).toBe('$0.138 a job')
    expect(eachWords('pt-br', 0.138)).toBe('US$ 0,138 por tarefa')
  })

  test('say how many were right and how long it took', () => {
    const way = { right: { passed: 9, total: 10 }, wait: 4200 }
    expect(factsOf('en', way, { whole: true, waits: true })).toEqual(['9 of 10 right', '4.2 s of waiting'])
    expect(factsOf('en', way, { whole: true })).toEqual(['9 of 10 right', '4.2 s'])
    expect(factsOf('pt-br', { right: way.right }, { whole: false })).toEqual(['9 de 10 fatos mantidos'])
  })
})
