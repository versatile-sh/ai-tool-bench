import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'
import { answers, candidatesOf } from './answers.server.ts'
import { byFront, ENOUGH, independentOf, type Ranked } from './front.ts'
import type { Group, LedgerSide } from './ledger.ts'
import { parseCase } from './parse.ts'
import { neverUsed } from './tool-use.ts'

type Shape = {
  version?: string
  change?: number
  items?: number
  used?: number
  jobs?: boolean
  simpler?: boolean
}

const ranked = ({
  version = '1.0.0',
  change = -10,
  items = 18,
  used,
  jobs = false,
  simpler = false,
}: Shape = {}): Ranked => {
  const entry = parseCase(
    {
      id: 'fixture',
      limits: `Version tested: tool ${version}.`,
      items: Array.from({ length: items }, (_, at) => ({ id: `item-${at}` })),
      arms: simpler ? [{ name: 'one-sentence', role: 'control' }] : [],
      harness: { judge: 'two AI models' },
    },
    () => 'tool',
  )!
  const source = { kind: 'bench' } as const
  const side: LedgerSide = {
    key: 'tool',
    arm: 'tool',
    label: { en: 'tool', 'pt-br': 'tool' },
    role: 'candidate',
    toolRuns: used === undefined ? undefined : { used, of: 32, where: '' },
    lines: [
      {
        state: 'saving-not-proven',
        losesFacts: false,
        quality: { pct: 100, verdict: 'held' },
        items,
        measures: { cost: { metric: 'cost in dollars', value: 1, change } },
      },
    ],
    source,
    proof: '',
  }
  const group: Group = {
    section: jobs ? 'jobs' : 'pieces',
    source,
    suite: 'ai',
    tool: 'tool',
    id: 'fixture',
    name: 'fixture',
    unit: { en: 'job', 'pt-br': 'tarefa' },
    deciding: 'cost',
    sides: [side],
  }
  return { group, entry, side }
}

const before = (first: Shape, second: Shape): void => {
  expect(byFront(ranked(first), ranked(second))).toBeLessThan(0)
  expect(byFront(ranked(second), ranked(first))).toBeGreaterThan(0)
}

describe('byFront', () => {
  test('puts a test where the tool was used before one where it never was', () => {
    before({ items: 2 }, { used: 0 })
  })

  test('puts a test that can reach a verdict before one that cannot', () => {
    before({ items: ENOUGH }, { items: ENOUGH - 1, jobs: true })
  })

  test('puts whole jobs with checked results before single steps, whoever checked them', () => {
    before({ jobs: true, version: '1.0.0' }, { version: '2.0.0' })
  })

  test('puts the newer version of a tool first', () => {
    before({ version: '2.0.0' }, { version: '1.9.0', simpler: true })
  })

  test('puts a test that tries a simpler option before one that does not', () => {
    before({ simpler: true, items: 6 }, { items: 60 })
  })

  test('puts the test with more cases first', () => {
    before({ items: 60, change: -40 }, { items: 6, change: 40 })
  })

  test('puts the less favourable result first when everything else is equal', () => {
    before({ change: 5 }, { change: -5 })
  })
})

describe('the tests in front', () => {
  const list = answers()

  test('can reach a verdict whenever any test of the tool can', () => {
    const able = new Set(
      suites
        .flatMap(candidatesOf)
        .filter(({ side, entry }) => !neverUsed(side) && independentOf(entry, side.arm) >= ENOUGH)
        .map(({ group }) => group.tool),
    )
    const short = list.filter((answer) => answer.independent < ENOUGH && able.has(answer.tool))

    expect(short.map((answer) => answer.tool)).toEqual([])
  })

  test('name the version of their tool', () => {
    expect(list.filter((answer) => !answer.release).map((answer) => answer.tool)).toEqual([])
  })
})
