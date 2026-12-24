import { describe, expect, test } from 'bun:test'
import { outcomeOf } from '../../app/components/outcome.ts'
import { findings, races, TASKS, type Compared, type Row } from '../../app/components/vxc/data.server.ts'
import { builtOf, isBroken, kindsOf } from '../../app/components/vxc/kinds.ts'
import { lostIn } from '../../app/components/vxc/score.tsx'
import { portugueseOf } from '../i18n/portuguese.ts'
import { suites } from '../suites.ts'
import type { Line } from './ledger.ts'
import { suiteData } from './store.server.ts'

const all = races()
const caseOf = (id: string) =>
  suites.flatMap((suite) => suiteData(suite).cases).find((entry) => entry.id === id)
const checkOf = (id: string) =>
  caseOf(id)?.standings.find(({ arm }) => arm === 'vxc')?.quality['same findings']
const mean = (values: number[]) => values.reduce((sum, value) => sum + value, 0) / values.length
const amountsOf = ({ time, memory }: Row) => time.concat(memory)

describe('vxc against golangci-lint', () => {
  test('has one race for each task with a result, in the order of a working day', () => {
    expect(all.map(({ id }) => id)).toEqual(TASKS.filter((id) => caseOf(`vxc-lint-${id}`)))
  })

  test('shows every repository that took part, with the time and the memory of both sides', () => {
    for (const { rows } of all) expect(rows.flatMap(amountsOf).every((value) => value > 0)).toBe(true)
  })

  test('averages the rows to the numbers of the headline', () => {
    for (const { rows, time, memory } of all)
      for (const side of [0, 1] as const) {
        expect(mean(rows.map((row) => row.time[side])) / time.values[side]).toBeCloseTo(1, 2)
        expect(mean(rows.map((row) => row.memory[side])) / memory.values[side]).toBeCloseTo(1, 2)
      }
  })

  test('keeps the losses of vxc, as many as the result and its text say', () => {
    for (const { id, rows } of all) {
      const entry = caseOf(`vxc-lint-${id}`)
      const said = entry?.declared?.limits?.match(/In (\d+) of the (\d+) repositories vxc needs more memory/)
      const check = checkOf(`vxc-lint-${id}`)

      expect(rows.filter(({ same }) => same).length).toBe(check?.passed ?? -1)
      expect(rows.length).toBe(check?.total ?? -1)
      if (said)
        expect([lostIn(rows, ({ memory }) => memory).length, rows.length]).toEqual([
          Number(said[1]),
          Number(said[2]),
        ])
    }
  })

  test('says how the repositories were chosen whenever some were left out', () => {
    for (const { id, rows, choice } of all) {
      const { tasks = '' } = caseOf(`vxc-lint-${id}`)?.harness ?? {}
      expect(choice !== undefined).toBe(/left out/i.test(tasks))
      if (!choice) continue
      expect(rows.length).toBe(choice.all - choice.out)
      expect(choice.failed).toBeGreaterThanOrEqual(0)
    }
  })

  test('says about the repositories left out what the check of the findings says', () => {
    const checked = findings()?.rows
    for (const { rows, choice } of all) {
      if (!checked || !choice) continue
      const others = checked.filter(({ end }) => end !== 'equal')
      const took = new Set(rows.map(({ id }) => id))
      expect(others.filter(({ id }) => took.has(id))).toEqual([])
      expect([choice.all, choice.differed, choice.nothing]).toEqual([
        checked.length,
        ...['different', 'nothing'].map((end) => others.filter((row) => row.end === end).length),
      ])
    }
  })
})

const words = (verdict: 'worse' | 'held') => {
  const line: Line = {
    state: 'no-saving-claimed',
    losesFacts: false,
    quality: { pct: 90, passed: 9, total: 10, verdict },
    qualityName: 'same findings',
    measures: {},
    items: 10,
  }
  return outcomeOf({ lines: [line] }, 'tokens', (en) => en)
}

describe('a test that claims no saving', () => {
  test('claims no saving and hides no loss', () => {
    expect(words('held')).toBe('No saving is claimed')
    expect(words('worse')).toBe('No saving is claimed, but the work got worse')
  })
})

const said = (some: (Compared | undefined)[]) =>
  kindsOf(some.flatMap((row) => row ?? [])).map(({ end, broken, name }) => [end, broken, name.en])

describe('the findings of both linters', () => {
  const rows = findings()?.rows ?? []
  const of = (end: string) => rows.filter((row) => row.end === end)
  const letterFor = ({ findings: found, errors, both }: (typeof rows)[number]) =>
    found?.[0] === found?.[1] &&
    errors?.[0] === errors?.[1] &&
    both === (found?.[0] ?? 0) + (errors?.[0] ?? 0)

  test('has every repository of the list once, as many as the result counts', () => {
    expect(new Set(rows.map(({ id }) => id)).size).toBe(rows.length)
    expect(rows.length).toBe(caseOf('vxc-findings')?.items.length ?? 0)
    expect([of('equal').length, of('equal').length + of('different').length]).toEqual([
      checkOf('vxc-findings')?.passed ?? 0,
      checkOf('vxc-findings')?.total ?? 0,
    ])
  })

  test('calls a repository equal only when both lists hold the same', () => {
    expect(of('equal').filter((row) => !letterFor(row))).toEqual([])
    expect(of('different').filter(letterFor)).toEqual([])
    expect(of('nothing').filter((row) => row.findings || row.errors)).toEqual([])
  })

  test('gives a reason for every repository that is not equal, in both languages', () => {
    const others = rows.filter(({ end }) => end !== 'equal')

    expect(others.filter(({ note }) => !note || !portugueseOf(note.en))).toEqual([])
  })

  test('puts every repository on one line of the card and in one part of that line', () => {
    const kinds = kindsOf(rows)

    expect(kinds.flatMap((kind) => kind.rows.map(({ id }) => id)).toSorted()).toEqual(
      rows.map(({ id }) => id).toSorted(),
    )
    for (const { rows: some, parts } of kinds)
      expect(parts.flatMap((part) => part.rows).length).toBe(some.length)
  })

  test('counts as equal only repositories that build, and shows every other one apart', () => {
    const built = builtOf(rows)
    const sure = rows.filter((row) => row.end !== 'nothing' && !isBroken(row))

    expect(built.all).toBe(sure.length)
    expect(built.equal).toBe(sure.filter(letterFor).length)
    expect(built.findings).toBe(sure.reduce((sum, row) => sum + (row.findings?.[0] ?? 0), 0))
    expect(built.shared).toBe(sure.reduce((sum, row) => sum + (row.both ?? 0), 0))
  })

  test('says that all are equal only while no repository that builds differs', () => {
    const [one, two, three]: Compared[] = ['one', 'two', 'three'].map((id) => ({
      id,
      end: 'equal',
      findings: [4, 4],
      both: 4,
    }))

    expect(said([one, two, three])).toEqual([['equal', false, 'build: all equal']])
    expect(said([one, two, three && { ...three, end: 'different' }])).toEqual([
      ['equal', false, 'build: equal'],
      ['different', false, 'builds: other findings'],
    ])
  })
})
