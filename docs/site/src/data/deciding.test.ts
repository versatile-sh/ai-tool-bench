import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { invented } from '../machine/invented.ts'
import { trial } from '../machine/trial.ts'
import { suites } from '../suites.ts'
import { candidatesOf, judged } from './answers.server.ts'
import { sentenceOf } from './answers.ts'

const timed = () =>
  suites.flatMap(candidatesOf).filter(({ side }) => {
    const measures = side.lines[0]?.measures
    return measures?.time && !measures.cost && !measures.tokens && !measures.lines
  })

const published = timed()

describe('a published test with no cost, size or lines', () => {
  test('is decided by its time, and its sentence names no price', () => {
    for (const candidate of published) {
      const { facts } = judged(candidate)
      expect([candidate.group.deciding, facts.change?.of]).toEqual(['time', 'time'])
      expect(sentenceOf(facts).en.toLowerCase()).not.toContain('cheaper')
    }
  })
})

describe('an invented test with no cost, size or lines', () => {
  const { begin, end } = trial(
    invented({
      id: 'vxc-lint-cold',
      metric: 'time in ms',
      wanted: [9, 9],
      sides: [
        { name: 'golangci-lint', role: 'baseline', values: [1000, 1000] },
        { name: 'vxc', role: 'candidate', values: [500, 500] },
      ],
    }),
  )
  beforeAll(begin)
  afterAll(end)

  test('is decided by its time and says how much of it is saved', () => {
    const [candidate, ...others] = timed()
    expect(others).toEqual([])
    expect(candidate?.group.deciding).toBe('time')
    expect(candidate && sentenceOf(judged(candidate).facts).en).toMatch(
      / the time .+ was typically 50% lower/,
    )
  })
})
