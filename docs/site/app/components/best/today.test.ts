import { describe, expect, test } from 'bun:test'
import { COST } from '../../../src/data/choices.ts'
import { savedWords } from './words.ts'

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
