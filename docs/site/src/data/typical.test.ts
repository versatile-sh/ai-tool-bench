import { describe, expect, test } from 'bun:test'
import { typicalShort, typicalWords } from './typical.ts'

const noun = { en: 'A typical job', 'pt-br': 'Uma tarefa típica' }

describe('the line about the typical item', () => {
  describe('with a change and a range', () => {
    const of = { typical: 0.5, interval: [-4.5, 6.7] as [number, number] }

    test('says both in the language of the page', () => {
      expect(typicalWords('en', noun, of)).toBe('A typical job: +0.5%, somewhere between -4.5% and +6.7%')
      expect(typicalWords('pt-br', noun, of)).toBe('Uma tarefa típica: +0,5%, algo entre -4,5% e +6,7%')
    })

    test('has a short form for a line of a list', () => {
      expect(typicalShort('en', noun, of)).toBe('a typical job: +0.5% (-4.5% to +6.7%)')
    })
  })

  describe('without a range', () => {
    test('says that there are too few examples for one', () => {
      expect(typicalWords('en', noun, { typical: 3 })).toContain('too few examples for a range')
    })
  })

  describe('without a typical change', () => {
    test('says why and gives no number', () => {
      expect(typicalWords('en', noun, {})).toBe('A typical job: no number, too few examples or mostly zero.')
      expect(typicalShort('en', noun, {})).toBe('')
    })
  })
})
