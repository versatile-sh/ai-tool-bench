import { describe, expect, test } from 'bun:test'
import { jobWords } from '../../app/components/best/words.ts'
import { readCeilings } from './ceilings.ts'
import { ceilings, choiceTable } from './choices.server.ts'
import { list, num, obj, text } from './parse.ts'
import { readDocument } from './store.server.ts'

describe('how much a whole job can save at most', () => {
  test('has the four parts of the price, or none of them when one is missing', () => {
    const whole = { test: 'a', usual: true, jobs: 'any', sessions: 2, read_pct: 40.4, most_pct: 2 }
    const parts = { read_pct: 40.4, written_pct: 25.5, beginning_pct: 23.1, reasoning_pct: 11 }
    expect(
      readCeilings([
        { ...whole, parts },
        { ...whole, parts: { ...parts, reasoning_pct: undefined } },
      ]).map((one) => one.parts),
    ).toEqual([{ read: 40.4, written: 25.5, beginning: 23.1, reasoning: 11 }, undefined])
  })

  test('has the shares of a session soon after another one whole, or not at all', () => {
    const whole = { test: 'a', usual: true, jobs: 'any', sessions: 2, read_pct: 26, most_pct: 1.4 }
    const parts = { read_pct: 40, written_pct: 25, beginning_pct: 23, reasoning_pct: 12 }
    const soon = { most_pct: 2.2, parts }
    expect(
      readCeilings([
        { ...whole, with_gift: soon },
        { ...whole, with_gift: { ...soon, most_pct: undefined } },
        { ...whole, with_gift: { ...soon, parts: { ...parts, read_pct: undefined } } },
      ]).map((one) => one.soonAfter),
    ).toEqual([
      { most: 2.2, parts: { read: 40, written: 25, beginning: 23, reasoning: 12 } },
      undefined,
      undefined,
    ])
  })

  test('has parts of the price that add up to the whole price, in every published recording', () => {
    for (const { test: id, parts, soonAfter, read } of ceilings()) {
      for (const shares of [parts, soonAfter?.parts].flatMap((one) => one ?? [])) {
        const all = shares.read + shares.written + shares.beginning + shares.reasoning
        expect([id, Math.abs(all - 100) < 0.25]).toEqual([id, true])
      }
      expect([id, Math.abs((parts?.read ?? read) - read) <= 0.2]).toEqual([id, true])
    }
  })

  test('has a beginning that is cheaper soon after another session, in every published recording', () => {
    for (const { test: id, parts, soonAfter } of ceilings())
      if (parts && soonAfter) expect([id, soonAfter.parts.beginning < parts.beginning]).toEqual([id, true])
  })

  test('is read with every number, and a recording without one is left out', () => {
    const whole = { test: 'a', usual: true, jobs: 'any', sessions: 2, read_pct: 40.4, most_pct: 0 }
    const command = { command: 'cat', pct: 21.8 }
    expect(
      readCeilings([
        { ...whole, without_a_way: [command, { command: 'sed' }, { pct: 3 }] },
        { ...whole, test: 'b', usual: undefined },
        { ...whole, most_pct: undefined },
        { ...whole, sessions: 0 },
        { ...whole, test: undefined },
        'a',
      ]),
    ).toEqual([
      {
        test: 'a',
        usual: true,
        jobs: 'any',
        sessions: 2,
        read: 40.4,
        most: 0,
        without: [{ command: 'cat', share: 21.8 }],
      },
      { test: 'b', usual: false, jobs: 'any', sessions: 2, read: 40.4, most: 0, without: [] },
    ])
    for (const other of [undefined, null, {}, 'text']) expect(readCeilings(other)).toEqual([])
  })
})

const sum = (values: (number | undefined)[]): number =>
  values.reduce<number>((all, one) => all + (one ?? 0), 0)

/** Every command that the counts do not tell apart. */
const OTHERS = 'other'

/** What one recording says when its sessions are added up here, with the savings of the ways that lose nothing. */
function again(recording: Record<string, unknown>) {
  const sessions = list(recording['sessions']).map(obj)
  const price = sum(sessions.map((one) => num(one['price_usd'])))
  const part = (usd: number): number => (100 * usd) / price
  const of = (command: string, field: string): number =>
    part(sum(sessions.map((one) => num(obj(obj(one['functions'])[command])[field]))))
  const commands = [...new Set(sessions.flatMap((one) => Object.keys(obj(one['functions']))))]
  const ways = (choiceTable()?.plain ?? []).filter(({ loss }) => !loss)
  const wayOf = (command: string) =>
    ways.find(({ job }) => `${jobWords(job ?? '').typed} `.startsWith(`${command} `))
  const saves = (command: string): number => -(wayOf(command)?.typical ?? 0) / 100
  const share = (command: string): number => of(command, 'usd')
  return {
    test: text(recording['case']),
    sessions: sessions.length,
    read: part(sum(sessions.map((one) => num(one['read_usd'])))),
    most: sum(commands.map((command) => of(command, 'reached_usd') * saves(command))),
    share,
    without: commands
      .filter((command) => command !== OTHERS && !wayOf(command))
      .toSorted((a, b) => share(b) - share(a)),
  }
}

/** Both sides are rounded to a tenth, the savings and the sum. */
const ROUNDED = 0.1

describe.skipIf(ceilings().length === 0)('the limits of the repository', () => {
  const counted = list(JSON.parse(readDocument('docs/commands.json') ?? '[]'))
    .map(obj)
    .map(again)

  test('stand for every recording in the order of the counts', () => {
    expect(ceilings().map((one) => one.test)).toEqual(counted.map((one) => one.test ?? ''))
  })

  test.each(ceilings())('are what the counted sessions add up to: $test', (one) => {
    const found = counted.find((other) => other.test === one.test)
    expect(found?.sessions).toBe(one.sessions)
    expect(Math.abs((found?.read ?? 0) - one.read)).toBeLessThan(ROUNDED)
    expect(Math.abs((found?.most ?? 0) - one.most)).toBeLessThan(ROUNDED)
    for (const { command, share } of one.without)
      expect(Math.abs((found?.share(command) ?? 0) - share)).toBeLessThan(ROUNDED)
  })

  test.each(ceilings())('name the commands without a shorter way that print most: $test', (one) => {
    const found = counted.find((other) => other.test === one.test)
    expect(one.without.map(({ command }) => command)).toEqual(
      found?.without.slice(0, one.without.length) ?? [],
    )
  })

  test('are explained where the page leads to', () => {
    expect(readDocument('docs/FUNCTIONS.md')).toContain('\n## What a whole job can save at most\n')
  })
})
