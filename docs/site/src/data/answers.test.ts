import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { COUNTED, sentenceOf, type Facts } from './answers.ts'
import { answers } from './answers.server.ts'
import { suiteData } from './store.server.ts'

const rate = (passed: number) => ({ pct: (passed / 92) * 100, passed, total: 92 })

const facts: Facts = {
  tool: 'caveman',
  state: 'saving-not-proven',
  quality: { check: 'information still visible', with: rate(83), without: rate(86), verdict: 'not proven' },
  change: {
    of: 'cost',
    percent: -12.5,
    unit: { en: 'per job', 'pt-br': 'por tarefa' },
    verdict: 'not proven',
  },
}

describe('sentenceOf', () => {
  describe('with a saving that is not proven', () => {
    const sentence = sentenceOf(facts)

    test('says so first and marks both numbers as possibly chance', () => {
      expect(sentence.en).toBe(
        'No saving is proven: 83 of 92 facts kept with caveman, against 86 of 92 without it (a gap that may be chance), and the cost per job was typically 12.5% lower, which may be chance.',
      )
    })

    test('writes Portuguese with its own numbers', () => {
      expect(sentence['pt-br']).toStartWith('Nenhuma economia comprovada: 83 de 92')
      expect(sentence['pt-br']).toContain('12,5%')
    })
  })

  describe('without a state', () => {
    test('says that nothing was judged yet', () => {
      expect(sentenceOf({ ...facts, state: undefined }).en).toStartWith('Not judged yet: 83 of 92')
    })
  })

  describe('when a simpler option gave the state', () => {
    const sentence = sentenceOf({
      ...facts,
      change: { ...facts.change!, verdict: 'improves' },
      versus: {
        control: { en: 'One plain sentence', 'pt-br': 'Uma frase simples' },
        reference: { en: 'No tool', 'pt-br': 'Sem ferramenta' },
        state: 'saves-quality-held',
      },
      simple: {
        change: {
          of: 'cost',
          percent: -20,
          unit: { en: 'per job', 'pt-br': 'por tarefa' },
          verdict: 'improves',
        },
        state: 'saves-quality-not-proven',
      },
    })

    test('judges the numbers against the reference first', () => {
      expect(sentence.en).toStartWith('Saves in most examples, and the work is still done: 83')
      expect(sentence.en).not.toContain('per job was typically 12.5% lower, which may be chance')
    })

    test('says what the option did on its own', () => {
      expect(sentence.en).toContain(
        '“One plain sentence” alone: the cost per job was typically 20% lower, but quality is not proven.',
      )
    })

    test('ends with the verdict against the option', () => {
      expect(sentence.en).toEndWith('Against “One plain sentence”, the verdict is: no saving is proven.')
      expect(sentence['pt-br']).toEndWith(
        'Contra “Uma frase simples”, o veredito é: nenhuma economia comprovada.',
      )
    })
  })

  describe('when the state changes', () => {
    test('changes the answer with it', () => {
      expect(sentenceOf({ ...facts, state: 'saves-quality-held' }).en).toStartWith(
        'Saves in most examples, and the work is still',
      )
    })
  })
})

describe('answers', () => {
  const list = answers()

  test('gives one answer to each tool that has a result', () => {
    const tools = list.map((answer) => answer.tool)
    expect(tools).toEqual([...new Set(tools)])
    expect(tools.length).toBeGreaterThan(0)
  })

  test('has words for everything that a case counts', () => {
    const checks = suites
      .flatMap((suite) => suiteData(suite).cases)
      .flatMap((entry) => entry.standings.flatMap((standing) => Object.keys(standing.quality)))
    expect(checks.filter((check) => !(check in COUNTED))).toEqual([])
  })
})

describe('sentenceOf a proven saving', () => {
  const held: Facts = {
    ...facts,
    state: 'saves-quality-held',
    quality: { check: 'right answer', with: rate(92), without: rate(92), verdict: 'held', general: false },
    change: { ...facts.change!, verdict: 'improves', says: 'cheaper', unchanged: 1 },
  }

  describe('with fewer than 35 projects and an item that did not change', () => {
    test('speaks of these jobs and of the examples that changed', () => {
      expect(sentenceOf(held).en).toStartWith(
        'Cheaper in most of the examples that changed (1 did not), and quality held on these jobs: ',
      )
      expect(sentenceOf(held)['pt-br']).toStartWith(
        'Mais barato na maioria dos exemplos que mudaram (1 não mudou), e manteve a qualidade nestas tarefas: ',
      )
    })
  })

  describe('with enough projects', () => {
    test('says that quality held', () => {
      const wide = { ...held, quality: { ...held.quality!, general: true } }
      expect(sentenceOf(wide).en).toStartWith(
        'Cheaper in most of the examples that changed (1 did not), and quality held: ',
      )
    })
  })
})

describe('sentenceOf a saving where only most examples moved', () => {
  test('says that the average may not have, instead of calling it chance', () => {
    const change = { ...facts.change!, mostOnly: 'better', unchanged: 0 } as const
    expect(sentenceOf({ ...facts, change }).en).toEndWith(
      'typically 12.5% lower, better in most examples, but the average may not have moved.',
    )
  })
})
