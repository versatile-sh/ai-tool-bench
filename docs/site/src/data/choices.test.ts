import { describe, expect, test } from 'bun:test'
import { closestOf, jobsIn, knownOf, passed, readChoices } from './choices.ts'

const REASONS = ['mixed', 'too-few', 'no-saving', 'no-quality', 'simpler-way', 'candidate', 'proven']

const written = (choices: object[], more: object = {}) =>
  Object.assign(
    { schema: 'ai-tool-bench-best/1', kind: 'measured', version: 'v1', from: 'a test', questions: 3 },
    { reasons: REASONS, choices },
    more,
  )

const one = (more: object) =>
  Object.assign(
    { test: 'pages', function: 'read a page', side: 'a', tool: 'alpha', tool_version: '1.0', examples: 9 },
    { against: 'raw', change_pct: -20, ci95_pct: [-30, -10], corrected_p: 0.01, state: 'off' },
    { reason: 'no-quality', why: 'The output is smaller, but something is lost.', added_ms: null },
    more,
  )

const tableOf = (...choices: object[]) => {
  const table = readChoices(written(choices))
  if (!table) throw new Error('no table')
  return table
}

describe('the table of choices', () => {
  test('is refused in another form, with invented numbers and without a choice', () => {
    expect(readChoices(written([one({})]))).toBeDefined()
    expect(readChoices(written([one({})], { schema: 'ai-tool-bench-best/2' }))).toBeUndefined()
    expect(readChoices(written([one({})], { kind: 'invented' }))).toBeUndefined()
    expect(readChoices(written([]))).toBeUndefined()
    expect(readChoices(undefined)).toBeUndefined()
  })

  test('keeps a missing number missing', () => {
    const table = tableOf(one({ change_pct: null, ci95_pct: null, corrected_p: null, function: undefined }))
    expect(table.choices[0]).toMatchObject({ test: 'pages', tool: 'alpha', on: false, parts: [] })
    for (const name of ['job', 'metric', 'typical', 'range', 'luck', 'added', 'notCounted'] as const)
      expect(table.choices[0]?.[name]).toBeUndefined()
  })

  test('says what a change is of, which kinds it holds for, and what nobody counted', () => {
    const kind = { name: 'small', items: 4, better: 3, examples: 2, change_pct: -9, ci95_pct: [-12, -5] }
    const more = {
      metric: 'cost in dollars',
      not_counted: 'the time to build it',
      kinds: [
        { ...kind, corrected_p: 0.02, state: 'on' },
        { ...kind, name: 'large', change_pct: null, ci95_pct: null, corrected_p: null, state: 'off' },
        { items: 3 },
      ],
    }
    const table = readChoices(written([one(more)], { missing: ['Nobody timed it.', 7] }))
    expect(table?.missing).toEqual(['Nobody timed it.'])
    expect(table?.choices).toMatchObject([
      {
        metric: 'cost in dollars',
        notCounted: 'the time to build it',
        parts: [
          {
            name: 'small',
            items: 4,
            better: 3,
            examples: 2,
            typical: -9,
            range: [-12, -5],
            luck: 0.02,
            on: true,
          },
          { name: 'large', on: false },
        ],
      },
    ])
    expect(table?.choices[0]?.parts[1]?.typical).toBeUndefined()
  })

  test('holds the ways without a tool apart, and refuses a choice that names neither', () => {
    const way = { tool: undefined, tool_version: undefined, plain: 'git status -sb' }
    const table = readChoices(
      written([one({}), one({ tool: undefined })], { plain: [one(way), one({ test: '' })] }),
    )
    expect(table?.choices).toHaveLength(1)
    expect(table?.plain).toMatchObject([{ plain: 'git status -sb', tool: '', version: '', on: false }])
    expect(table && jobsIn(table, table.plain).map(({ id, choices }) => [id, choices.length])).toEqual([
      ['read a page', 1],
    ])
    expect(tableOf(one({})).plain).toEqual([])
  })

  test('says whether a loss is proven or still open', () => {
    const [proven, open, unchecked] = tableOf(
      one({}),
      one({ why: 'The output is smaller, but it is not proven that nothing is lost.' }),
      one({ why: 'The output is smaller, but nobody checked what is lost.' }),
    ).choices
    expect([proven?.loss, open?.loss, unchecked?.loss]).toEqual(['proven', 'open', undefined])
  })
})

describe('the jobs of the table', () => {
  test('hold every tool once, the one that came furthest first, and leave out tests of several jobs', () => {
    const table = tableOf(
      one({ side: 'a', reason: 'no-saving' }),
      one({ side: 'b', reason: 'candidate' }),
      one({ side: 'c', reason: 'no-quality', change_pct: -40 }),
      one({ side: 'd', reason: 'no-quality', change_pct: -50 }),
      one({ side: 'e', function: undefined, reason: 'mixed' }),
    )
    const [job, ...rest] = jobsIn(table)
    expect(rest).toEqual([])
    expect(job?.choices.map(({ side }) => side)).toEqual(['b', 'd', 'c', 'a'])
    expect(job?.choices.map((choice) => passed(table, choice))).toEqual([5, 3, 3, 2])
  })

  test('hold a named loss right below a proven tool, with its saving and the questions it passed', () => {
    const reasons = ['mixed', 'too-few', 'no-saving', 'no-quality', 'candidate', 'named-loss', 'proven']
    const parts = [{ kind: 'titles', lost: 4, of: 48 }]
    const saving = { test: 'work-pages', change_pct: -42, examples: 11 }
    const sides = [
      one({ side: 'a', reason: 'candidate' }),
      one({ side: 'b', reason: 'named-loss', state: 'named_loss', loss: { words: 'x', parts }, saving }),
    ]
    const table = readChoices(written(sides, { reasons }))
    if (!table) throw new Error('no table')
    const [first, second] = jobsIn(table)[0]?.choices ?? []

    expect([first?.side, second?.side]).toEqual(['b', 'a'])
    expect(first?.named).toEqual({ parts, test: 'work-pages', change: -42, examples: 11 })
    expect(first && passed(table, first)).toBe(3)
    expect(knownOf([{ on: false, change: -70, named: true }])).toBe('named-loss')
    expect(knownOf([{ on: true }, { on: false, named: true }])).toBe('proven')
  })

  test('are proven with one tool that is on', () => {
    expect(
      knownOf([
        { on: false, change: -90 },
        { on: true, change: -20 },
      ]),
    ).toBe('proven')
  })

  test('are open while a tool makes the text shorter or its change is not known', () => {
    expect(
      knownOf([
        { on: false, change: 12 },
        { on: false, change: -20 },
      ]),
    ).toBe('none-proven')
    expect(knownOf([{ on: false }])).toBe('none-proven')
  })

  test('have no saving when every tool leaves the text as long or longer', () => {
    const tried = [
      { on: false, change: 34 },
      { on: false, change: 0 },
      { on: false, change: -0.6 },
    ]
    expect(knownOf(tried)).toBe('nothing-saves')
    expect(closestOf(tried)).toBeUndefined()
  })

  test('have the first tool that saves as the closest one', () => {
    const tried = [
      { on: false, change: 5, side: 'longer' },
      { on: false, change: -12, side: 'first' },
      { on: false, change: -80, side: 'second' },
      { on: false, side: 'too early to tell' },
    ]
    expect(closestOf(tried)?.side).toBe('first')
  })

  test('never have a tool that makes the work worse as the closest one, however much it saves', () => {
    const worse = { on: false, change: -90, worse: true, side: 'worse' }
    const slower = { on: false, change: -5, side: 'saves less' }
    expect(closestOf([worse, slower])?.side).toBe('saves less')
    expect(knownOf([worse, slower])).toBe('none-proven')
    expect(closestOf([worse])).toBeUndefined()
    expect(knownOf([worse])).toBe('saves-with-loss')
  })

  test('have a tool that nobody can judge yet as the closest one, where no other saves', () => {
    const tried = [
      { on: false, change: 5, side: 'longer' },
      { on: false, side: 'too early to tell' },
    ]
    expect(closestOf(tried)?.side).toBe('too early to tell')
    expect(knownOf(tried)).toBe('none-proven')
  })
})
