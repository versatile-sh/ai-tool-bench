import { describe, expect, test } from 'bun:test'
import { runOf } from './summary.tsx'

const english = { language: 'en' as const, t: (en: string) => en }

const portuguese = { language: 'pt-br' as const, t: (_en: string, pt: string) => pt }

const jobs = (runs: [number, number]) => ({ model: 'claude-sonnet-5-6', count: 13, main: { runs } })

describe('the line on how often a test ran', () => {
  test('gives one number where every job ran as often', () => {
    expect(runOf(jobs([10, 10]), english)).toContain('10 runs per side')
    expect(runOf(jobs([1, 1]), portuguese)).toContain('1 vez de cada lado')
  })

  test('gives the fewest and the most where the jobs differ', () => {
    expect(runOf(jobs([9, 10]), english)).toContain('9 to 10 runs per side')
    expect(runOf(jobs([9, 10]), portuguese)).toContain('de 9 a 10 vezes de cada lado')
  })
})
