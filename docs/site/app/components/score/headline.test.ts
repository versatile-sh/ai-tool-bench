import { describe, expect, test } from 'bun:test'
import type { Answer } from '../../../src/data/scorecard.ts'
import { toneOf } from '../../../src/data/tone.ts'
import { headlineFor, type Told } from './headline.ts'

const answer = (part: Partial<Answer>): Answer => ({
  main: 'price',
  change: 0,
  proven: false,
  failed: false,
  lost: false,
  ...part,
})

const read = (part: Partial<Answer>): Answer => answer({ main: 'read', ...part })

const written = (language: 'en' | 'pt-br', told: Told): string => {
  const { before, mark, after } = headlineFor(language, told)
  return `${before}${mark}${after}`
}

const both = (told: Told): string[] => [written('en', told), written('pt-br', told)]

describe('the headline of a test', () => {
  test.each<[part: Partial<Answer>, en: string, pt: string]>([
    [{ change: -14, proven: true }, '14% cheaper.', '14% mais barato.'],
    [
      { change: -45, proven: true, simpler: { name: { en: 'x', 'pt-br': 'x' }, more: false } },
      '45% cheaper, with a catch.',
      '45% mais barato, com ressalva.',
    ],
    [
      { change: -45, proven: true, doubt: true },
      '45% cheaper, but may make more mistakes.',
      '45% mais barato, mas pode errar mais.',
    ],
    [{ change: 0.4 }, 'Almost no change.', 'Quase nada muda.'],
    [{ change: -2.7 }, 'No clear difference.', 'Sem diferença clara.'],
    [{ change: 2.6 }, 'No clear difference.', 'Sem diferença clara.'],
    [{ change: -3.8, typical: -3.9, interval: [-7.5, -0.6] }, 'Probably saves.', 'Provavelmente economiza.'],
    [{ change: 2.6, typical: 3, interval: [0.9, 5.8] }, 'Probably costs more.', 'Provavelmente custa mais.'],
    [{ change: 35, few: true }, 'Too few tests to say.', 'Poucos testes para dizer.'],
    [{ change: 99, proven: true }, '99% more expensive.', '99% mais caro.'],
  ])('says of whole jobs %o: %s', (part, en, pt) => {
    expect(both({ answer: answer(part) })).toEqual([en, pt])
  })

  test.each([
    [{ change: -36, proven: true }, '36% shorter.', '36% menor.'],
    [
      { change: -92, proven: true, lost: true, loss: 0.08, doubt: true },
      '92% shorter, but it loses things.',
      '92% menor, mas perde coisa.',
    ],
    [
      { change: -36, proven: true, textOnly: true },
      '36% shorter, whole job not tested yet.',
      '36% menor, tarefa inteira ainda sem teste.',
    ],
    [{ change: 0 }, 'Same length.', 'Mesmo tamanho.'],
    [{ change: -0.6, proven: true }, 'Almost no change.', 'Quase nada muda.'],
    [{ change: 56, proven: true }, '56% longer.', '56% maior.'],
  ])('says of a single step %o: %s', (part, en, pt) => {
    expect(both({ answer: read(part) })).toEqual([en, pt])
  })

  test('keeps a small loss out of no headline', () => {
    const small = read({ change: -72, proven: true, lost: true, loss: 0.012, doubt: true })
    expect(written('en', { answer: small })).toBe('72% shorter, but it loses things.')
  })

  test('says of work that got worse without a saving that it did', () => {
    expect(written('en', { answer: answer({ change: 0.2, spoiled: true }) })).toBe('The work got worse.')
    expect(written('en', { answer: read({ change: -19, spoiled: true, lost: true }) })).toBe('Loses things.')
  })

  test('answers the tests without a number of their own', () => {
    expect(both({ unused: true })).toEqual(['Never used.', 'Nunca usado.'])
    expect(written('en', { word: { en: 'Same findings', 'pt-br': 'Mesmos avisos' } })).toBe('Same findings.')
    expect(written('en', { timed: { change: -85.6, tone: 'good' } })).toBe('86% faster.')
    expect(written('en', {})).toBe('No result yet.')
  })

  test('is one sentence with a marked part in the colour of the test, in every case', () => {
    const cases = [-50, -2, -0.5, 0, 0.5, 2, 50].flatMap((change) =>
      (['price', 'read'] as const).flatMap((main) =>
        [{}, { proven: true }].flatMap((proof) =>
          [{}, { spoiled: true }, { lost: true, loss: 0.2 }, { fewer: true }, { doubt: true }].map((worse) =>
            answer({ main, change, ...proof, ...worse }),
          ),
        ),
      ),
    )
    for (const one of cases)
      for (const language of ['en', 'pt-br'] as const) {
        const { before, mark, after, tone } = headlineFor(language, { answer: one })
        const whole = `${before}${mark}${after}`
        expect(mark).not.toBe('')
        expect(whole.endsWith('.')).toBe(true)
        expect(whole).not.toContain('{n}')
        expect(tone).toBe(toneOf(one).tone)
      }
  })
})
