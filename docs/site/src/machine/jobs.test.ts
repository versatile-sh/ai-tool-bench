import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { suites } from '../suites.ts'
import { fileAt } from './files.server.ts'
import { invented, SENTENCE } from './invented.ts'
import { trial } from './trial.ts'
import { faults } from './validate.ts'

type Found = Record<string, unknown>

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const isFound = (value: unknown): value is Found => typeof value === 'object' && value !== null

const text = (path: string): string => fileAt(path)?.body ?? ''

const read = (path: string): Found => {
  const parsed: unknown = JSON.parse(text(path) || 'null')
  if (!isFound(parsed)) throw new Error(`${path} holds nothing`)
  return parsed
}

const LIBRARIES = ['alpha', 'beta', 'gamma', 'delta', 'epsilon', 'zeta']
const JOBS = ['build', 'fix'].flatMap((group) => LIBRARIES.map((family) => ({ group, family })))
const TRIES = 5
const CHECK = 'right and safe'

const MEASURES = {
  'cost in dollars': { field: 'cost_usd', value: 0.1 },
  'total time in ms': { field: 'wall_ms', value: 40_000 },
  requests: { field: 'requests', value: 12 },
  'fresh input tokens': { field: 'fresh_tokens', value: 16_000 },
  'cached input tokens': { field: 'cached_tokens', value: 64_000 },
  'output tokens': { field: 'output_tokens', value: 3000 },
  'thinking tokens': { field: 'thinking_tokens', value: 800 },
}

type Measure = keyof typeof MEASURES

const measures = Object.keys(MEASURES).filter((name): name is Measure => name in MEASURES)

/** What each side does to every number, and how many of all tries come out right. All of it is invented. */
const SIDES = [
  { name: 'no-tool', role: 'baseline', by: 1, right: 60 },
  { name: 'one-sentence', role: 'control', by: 0.95, right: 57 },
  { name: 'caveman', role: 'candidate', by: 0.75, right: 58, runs: { used: 60, of: 60, where: 'here' } },
  { name: 'rtk', role: 'candidate', by: 1.01, right: 59 },
]

const total = (measure: Measure, by: number): number => MEASURES[measure].value * JOBS.length * by
const passOf = (passed: number) => ({ passed, total: 60, pct: (100 * passed) / 60 })

const pairOf = (measure: Measure, by: number) => ({
  n: JOBS.length,
  dropped: 0,
  independent: LIBRARIES.length,
  reference_total: total(measure, 1),
  candidate_total: total(measure, by),
  total_change_pct: Math.round(1000 * (by - 1)) / 10,
  geomean_change_pct: Math.round(1000 * (by - 1)) / 10,
  ci95_pct: [100 * (by - 1) - 5, 100 * (by - 1) + 5],
  better: by < 1 ? 6 : 0,
  worse: by > 1 ? 6 : 0,
  equal: 0,
  verdict: by < 0.9 ? 'improves' : 'not proven',
})

const right = (value: number, reference: number) => ({
  n: 12,
  dropped: 0,
  independent: 6,
  reference,
  candidate: value,
  change_pct: Math.round(1000 * (value / reference - 1)) / 10,
  ci95_pct: [-30, -10],
  verdict: 'less per right result',
})

type Recorded = { provisional?: string; rtkUsed?: number }

/** How many of the five tries of one job are right, so that all jobs together give the total of the side. */
const passedIn = (index: number, all: number): number => TRIES - (index < 60 - all ? 1 : 0)

const result = ({ provisional, rtkUsed = 0 }: Recorded) => ({
  id: 'agent-sessions',
  title: SENTENCE,
  question: SENTENCE,
  evidence: 'recorded',
  harness: {
    board: SENTENCE,
    model: 'claude-sonnet-5-6',
    runs: SENTENCE,
    quality: SENTENCE,
    measured_by_kind: 'this-bench',
    date: '2030-01-02',
    provisional,
  },
  arms: SIDES.map(({ name, role, runs }) => ({
    name,
    role,
    tool_runs: name === 'rtk' ? { used: rtkUsed, of: 60, where: 'here' } : runs,
  })),
  metric_specs: measures.map((name) => ({ name, field: MEASURES[name].field })),
  standings: SIDES.map(({ name, role, by, right: passed }) => ({
    arm: name,
    role,
    quality: { [CHECK]: passOf(passed) },
    scores: Object.fromEntries(
      measures.map((measure) => [
        measure,
        { n: JOBS.length, total: total(measure, by), mean: total(measure, by) / JOBS.length },
      ]),
    ),
  })),
  comparisons: SIDES.slice(1).map(({ name, by, right: passed }) => ({
    arm: name,
    against: 'no-tool',
    state: by < 0.9 ? 'saves-quality-held' : 'saving-not-proven',
    metrics: Object.fromEntries(measures.map((measure) => [measure, pairOf(measure, by)])),
    outcomes: { [CHECK]: { reference: passOf(60), candidate: passOf(passed), verdict: 'held' } },
    per_right_result: { cost: right(Math.round(1000 * by) / 10_000, 0.1) },
  })),
  items: JOBS.map(({ group, family }, index) => ({
    id: `${group}-${family}`,
    group,
    family,
    metrics: Object.fromEntries(
      measures.map((measure) => [
        measure,
        Object.fromEntries(SIDES.map(({ name, by }) => [name, MEASURES[measure].value * by])),
      ]),
    ),
    outcomes: {
      [CHECK]: Object.fromEntries(
        SIDES.map(({ name, right: passed }) => [name, { passed: passedIn(index, passed), total: TRIES }]),
      ),
    },
  })),
})

const CASE = `id = "agent-sessions"
title = ${JSON.stringify(SENTENCE)}
question = ${JSON.stringify(SENTENCE)}

[harness]
board = ${JSON.stringify(SENTENCE)}
model = "claude-sonnet-5-6"
measured_by_kind = "this-bench"
date = "2030-01-02"

[source]
evidence = "recorded"
`

const recording = (recorded: Recorded = {}, more: Record<string, string> = {}) =>
  trial({
    'results/agent-sessions.json': JSON.stringify(result(recorded)),
    'cases/agent-sessions/case.toml': CASE,
    ...more,
  })

/** The table of choices with this recording alone in it, as something to watch. */
const WATCHED = {
  schema: 'ai-tool-bench-best/1',
  version: 'a-test',
  kind: 'measured',
  from: 'a test',
  questions: 1,
  reasons: ['too-few', 'first-part', 'proven'],
  missing: ['agent-sessions: the time to build the map is not in the numbers.'],
  choices: [
    {
      test: 'agent-sessions',
      function: 'ask how a code base hangs together',
      side: 'caveman',
      tool: 'caveman',
      tool_version: '4.3.0',
      examples: 6,
      metric: 'cost in dollars',
      against: 'no-tool',
      change_pct: -31,
      ci95_pct: [-40, -20],
      corrected_p: null,
      state: 'off',
      reason: 'first-part',
      why: 'To watch.',
      added_ms: null,
      not_counted: 'the time to build the map',
      kinds: [
        {
          name: 'who calls it',
          items: 6,
          better: 6,
          examples: 3,
          change_pct: null,
          ci95_pct: null,
          state: 'off',
        },
      ],
    },
  ],
}

/** The same with a tool whose first part shows no saving. */
const UNDECIDED = {
  ...WATCHED,
  choices: WATCHED.choices.map((choice) => ({ ...choice, side: 'rtk', tool: 'rtk', change_pct: 3 })),
}

const file = (tool: string): Found => read(`/data/v1/tests/${tool}/agent-sessions.json`)

const UNKNOWN = suites
  .flatMap(({ planned, tools }) => planned.map((tool) => ({ tool, name: tools[tool]?.name ?? tool })))
  .filter(({ tool }) => tool !== 'caveman')
  .map(({ name }) => name)
const WORKED = `- An AI has worked with only these tools so far: caveman. Not known yet for ${UNKNOWN.join(', ')}`

describe('a test in which an AI does whole jobs', () => {
  const { begin, end } = recording()
  beforeAll(begin)
  afterAll(end)

  test.each(['caveman', 'rtk'])('%s keeps to the published schema, in the test and in the tool', (tool) => {
    const schema = read('/data/v1/schema.json')
    expect(faults(file(tool), schema)).toEqual([])
    expect(faults(read(`/data/v1/tools/${tool}.json`), schema)).toEqual([])
    expect(faults(read('/data/v1/index.json'), schema)).toEqual([])
  })

  test('holds every measure of its page, one job on average and all tries added up', () => {
    const { answer, summary } = file('caveman')
    expect(answer).toMatchObject({ id: 'yes', sentence: { en: 'Each job is 25% cheaper and still passes.' } })
    expect(summary).toMatchObject([
      { measure: 'right_answers', without: { value: 60, of: 60 }, with: { value: 58, of: 60 } },
      {
        measure: 'total_time',
        unit: 'ms',
        without: { value: 40_000 },
        with: { value: 30_000 },
        difference: { en: '10.0 s faster', 'pt-br': '10,0 s mais rápido' },
        judged: 'better',
      },
      { measure: 'reasoning_tokens', without: { value: 800 }, with: { value: 600 } },
      { measure: 'requests_to_the_ai', without: { value: 12 }, with: { value: 9 } },
      {
        measure: 'text_to_read',
        without: { value: 80_000, from_the_cache_pct: 80 },
        with: { value: 60_000, from_the_cache_pct: 80 },
      },
      { measure: 'text_written', without: { value: 3000 }, with: { value: 2250 } },
      {
        measure: 'price',
        unit: 'dollars',
        without: { value: 0.1 },
        with: { value: 0.075 },
        judged: 'better',
      },
    ])
  })

  test('names the job that came out worst, in the file, the map and the long text', () => {
    const said =
      '2 jobs did worse. The worst: Build · alpha. With caveman it was right in 4 of 5 sessions, without in 5 of 5.'
    expect(file('caveman')).toMatchObject({
      went_wrong: {
        sentence: {
          en: said,
          'pt-br':
            '2 tarefas saíram piores. A pior: Criar · alpha. Com caveman acertou em 4 de 5 vezes, sem em 5 de 5.',
        },
        jobs_worse: 2,
        without: { passed: 5, of: 5 },
        with: { passed: 4, of: 5 },
      },
    })
    expect(text('/llms.txt')).toContain(`    - What went wrong: ${said}`)
    expect(text('/llms-full.txt')).toContain(`- What went wrong: ${said}`)
  })

  test('says what one right job takes, and why the parts of the time are missing', () => {
    const { results, time_of_a_job: parts } = file('caveman')
    expect(results).toMatchObject([
      { side: 'caveman', per_right_job: [{ measure: 'cost', without: 0.1, with: 0.075, change_pct: -25 }] },
      { side: 'one-sentence' },
    ])
    expect(parts).toMatchObject({
      not_measured: { en: 'The result does not say where the time of a job went.' },
    })
  })

  test('tells the simpler way in jobs and prices, by the rule of the tool', () => {
    const { simpler_ways: ways } = file('caveman')
    expect(ways).toMatchObject([
      {
        side: 'one-sentence',
        change_pct: -5,
        examples_less: 12,
        sentence: {
          en: 'Each job is 5% cheaper in this test, but more tests are needed to be sure. Cheaper in 12 of 12 jobs. 57 of 60 jobs right and safe, against 60 of 60 with nothing added.',
        },
      },
    ])
  })

  test('stands in the map with price, right answers, time, reasoning and requests', () => {
    expect(text('/llms.txt')).toContain(
      'Price: $0.100 without, $0.075 with, 25% cheaper (better); Right answers: 60 of 60 without, 58 of 60 with, 2 fewer (not clear); Total time: 40.0 s without, 30.0 s with, 10.0 s faster (better); Reasoning tokens: 800 without, 600 with, 200 fewer (better); Requests to the AI: 12 without, 9 with, 3 fewer (better).',
    )
  })

  test('has a table of its jobs with both sides in the long text', () => {
    expect(text('/llms-full.txt')).toContain(
      '| Build · alpha | $0.100 → $0.075 | -25.0% | 5 of 5 → 4 of 5 | 40.0 s → 30.0 s | 800 → 600 | 12 → 9 |',
    )
    expect(text('/pt-br/llms-full.txt')).toContain('| Criar · alpha | US$ 0,100 → US$ 0,075 | -25,0% |')
  })
})

describe('a tool that was installed and that no run used', () => {
  const { begin, end } = recording()
  beforeAll(begin)
  afterAll(end)

  test('gets no verdict, only what the page says', () => {
    expect(file('rtk')['answer']).toMatchObject({
      id: 'never-used',
      word: { en: 'No result about the tool' },
      sentence: { en: expect.stringContaining('rtk was not used in any of 60 runs') },
    })
  })

  test('is not blamed for the job that came out worse', () => {
    expect(file('rtk')).not.toHaveProperty('went_wrong')
    expect(text('/llms.txt')).not.toContain('With rtk it was right in')
  })

  test('still waits for its first result in the map, unlike the tool that was used', () => {
    expect(text('/llms.txt')).toContain(WORKED)
  })
})

describe('a tool that Claude left alone in most sessions', () => {
  const { begin, end } = recording({ rtkUsed: 21 })
  const said = {
    en: 'Claude had rtk in 60 sessions and used it in 21. All of them count, so this test says little about rtk itself.',
    'pt-br':
      'O Claude tinha o rtk em 60 sessões e usou em 21. Todas contam, então este teste diz pouco sobre o rtk em si.',
  }
  beforeAll(begin)
  afterAll(end)

  test('keeps its answer, with what the test cannot tell beside it and first among the open questions', () => {
    const { answer, use_of_the_tool: use, stays_open: open } = file('rtk')
    expect(answer).toMatchObject({ id: 'unproven', because: said })
    expect(use).toEqual({ used: 21, of: 60, sentence: said })
    expect(open).toEqual({
      en: expect.stringMatching(/^Claude had rtk in 60 sessions .+ about rtk itself\. \w/),
      'pt-br': expect.stringMatching(/^O Claude tinha o rtk em 60 sessões .+ sobre o rtk em si\. \w/),
    })
    expect(faults(file('rtk'), read('/data/v1/schema.json'))).toEqual([])
  })

  test('is told so in the map, the long text and the file of the tool', () => {
    expect(text('/llms.txt')).toContain(said.en)
    expect(text('/pt-br/llms.txt')).toContain(said['pt-br'])
    expect(text('/llms-full.txt')).toContain(said.en)
    expect(read('/data/v1/tools/rtk.json')).toMatchObject({
      tests: [{ use_of_the_tool: { used: 21, of: 60 } }],
    })
  })

  test('has one job that did worse, which does not say that all others went well', () => {
    expect(file('rtk')).toMatchObject({
      went_wrong: {
        sentence: { en: expect.stringMatching(/^One job did worse: Build · alpha\. With rtk /) },
      },
    })
  })
})

describe('a tool that Claude used in three of four sessions', () => {
  const { begin, end } = recording({ rtkUsed: 45 })
  beforeAll(begin)
  afterAll(end)

  test('has the count and no doubt about what the test tells', () => {
    expect(file('rtk')).toMatchObject({ use_of_the_tool: { used: 45, of: 60 } })
    expect(file('rtk')['answer']).not.toHaveProperty('because')
    expect(text('/llms.txt')).toContain(
      '    - Use of the tool: rtk was used in 45 of 60 runs. All of them are counted.',
    )
  })
})

describe('a tool with a test of texts and one with an AI', () => {
  const { begin, end } = recording(
    { rtkUsed: 60 },
    invented({
      id: 'rtk-commands',
      wanted: [9, 9],
      sides: [
        { name: 'raw', role: 'baseline', values: [100, 100] },
        { name: 'rtk', role: 'candidate', values: [80, 80] },
      ],
    }),
  )
  beforeAll(begin)
  afterAll(end)

  test('waits only for what neither of them measured', () => {
    const { not_measured: gaps, tests } = read('/data/v1/tools/rtk.json')
    expect(tests).toEqual(
      expect.arrayContaining(['rtk-commands', 'agent-sessions'].map((id) => expect.objectContaining({ id }))),
    )
    const open = (Array.isArray(gaps) ? gaps : []).map(({ measure }) => measure)
    for (const measured of ['right_answers', 'total_time', 'price', 'text_to_read'])
      expect(open).not.toContain(measured)
  })
})

const [suite] = suites
const untested = Object.keys(suite?.awaited ?? {}).find((tool) => !SIDES.some(({ name }) => name === tool))

describe.skipIf(!untested)('a tool that no test has', () => {
  const { begin, end } = recording()
  beforeAll(begin)
  afterAll(end)

  test('has a file that says so, and what will be measured', () => {
    const { answer, tests, not_measured: gaps } = read(`/data/v1/tools/${untested}.json`)
    expect(answer).toMatchObject({ id: 'no-result' })
    expect(tests).toEqual([])
    expect(gaps).toMatchObject([{ measure: 'whole_jobs', name: { en: 'Whole jobs with Claude' } }])
    const name = suite?.tools[untested ?? '']?.name ?? untested
    const line = text('/llms.txt')
      .split('\n')
      .find((one) => one.startsWith(`- [${name}]`))
    expect(line).toEndWith(' No result yet.')
  })
})

describe('the first part of a recording', () => {
  const { begin, end } = recording(
    { provisional: 'first part, 50 of 135 pairs' },
    { 'results/best.json': JSON.stringify(WATCHED) },
  )
  beforeAll(begin)
  afterAll(end)

  test('says how far it is and that fewer jobs came out right', () => {
    expect(file('caveman')['answer']).toMatchObject({
      sentence: {
        en: expect.stringMatching(
          /25% cheaper, but fewer jobs came out right\. First part, 50 of 135 pairs\.$/,
        ),
        'pt-br': expect.stringMatching(
          /25% mais barat[ao], mas menos tarefas deram certo\. Primeira parte, 50 de 135 pares\.$/,
        ),
      },
      first_part: { pairs: 50, of: 135 },
    })
    expect(text('/llms.txt')).toContain('- First part: The recording goes on.')
  })

  test('chooses nothing in the table, which speaks of its price and of what is not in it', () => {
    const table = read('/data/v1/best.json')
    expect(faults(table, read('/data/v1/schema.json'))).toEqual([])
    expect(table).toMatchObject({
      jobs: [
        {
          name: { 'pt-br': 'Perguntar como as partes de um código se ligam' },
          answer: { id: 'none-proven' },
          closest: {
            state: 'off',
            metric: 'cost in dollars',
            change_pct: -25,
            typical_change_pct: -31,
            first_part: { pairs: 50, of: 135 },
            not_counted: { 'pt-br': 'o tempo para montar o mapa' },
            facts: { not_measured: { en: expect.stringContaining('An AI works in this test itself') } },
            why: {
              en: '25% cheaper so far, but only a first part is recorded, 50 of 135 pairs. Not counted: the time to build the map.',
              'pt-br':
                '25% mais barato até agora, mas só uma primeira parte está gravada, 50 de 135 pares. Fora da conta: o tempo para montar o mapa.',
            },
            kinds: [
              { name: { 'pt-br': 'quem chama' }, state: 'off', typical_change_pct: { not_measured: {} } },
            ],
          },
        },
      ],
      still_open: [{ en: 'Still to measure: how long each tool takes to answer.' }],
    })
  })
})

describe('a first part that decides nothing yet', () => {
  const { begin, end } = recording(
    { provisional: 'first part, 50 of 135 pairs', rtkUsed: 60 },
    { 'results/best.json': JSON.stringify(UNDECIDED) },
  )
  beforeAll(begin)
  afterAll(end)

  test('leaves its job open in the table, in the words of its page and without a number', () => {
    expect(file('rtk')['answer']).toMatchObject({
      id: 'unproven',
      word: { en: 'No clear saving so far', 'pt-br': 'Sem economia clara até agora' },
      sentence: { en: expect.stringMatching(/ We decide at 135 pairs, 50 so far\.$/) },
    })
    expect(read('/data/v1/best.json')).toMatchObject({
      jobs: [
        {
          answer: { id: 'none-proven' },
          closest: {
            tool: 'rtk',
            why: {
              en: 'No clear saving so far: 50 of 135 pairs recorded. Not counted: the time to build the map.',
              'pt-br':
                'Sem economia clara até agora: 50 de 135 pares gravados. Fora da conta: o tempo para montar o mapa.',
            },
            missing: { en: 'The rest of the recording.' },
          },
        },
      ],
    })
  })
})

const changeOf = (job: string, side: string): Record<string, string> => ({
  [`cases/agent-sessions/proof/${job}/${side}/1.1/changes.diff`]: 'a change',
})

const whyNoOutput = (): string => {
  const left = file('caveman')['left_out_of_examples']
  return JSON.stringify(
    Array.isArray(left) ? left.find((one) => isFound(one) && one['field'] === 'output') : '',
  )
}

describe('the work of the sessions', () => {
  describe('when the repository keeps a record and the changes of some jobs', () => {
    const { begin, end } = recording(
      {},
      {
        'cases/agent-sessions/recording.json': '{}',
        ...changeOf('build-alpha', 'no-tool'),
        ...changeOf('build-alpha', 'caveman'),
        ...changeOf('fix-beta', 'caveman'),
      },
    )
    beforeAll(begin)
    afterAll(end)

    test('each side with a folder leads to it', () => {
      const [first] = [file('caveman')['examples']].flat()
      const sides = JSON.stringify(first).match(/"work":"[^"]+"/g) ?? []
      expect(sides.map((one) => one.replace(/.*\/tree\/[^/]+\//, ''))).toEqual([
        'cases/agent-sessions/proof/build-alpha/no-tool"',
        'cases/agent-sessions/proof/build-alpha/caveman"',
      ])
    })

    test('the record is among the files, and it says why a folder is missing', () => {
      expect(JSON.stringify(file('caveman')['files'])).toContain('cases/agent-sessions/recording.json')
      expect(whyNoOutput()).toContain('in the field “reply”')
      expect(whyNoOutput()).toContain('Where there is no folder, the record says why.')
    })

    test('the file follows its schema', () => {
      expect(faults(file('caveman'), read('/data/v1/schema.json'))).toEqual([])
    })
  })

  describe('when it keeps a record alone', () => {
    const { begin, end } = recording({}, { 'cases/agent-sessions/recording.json': '{}' })
    beforeAll(begin)
    afterAll(end)

    test('no folder is spoken of', () => {
      expect(whyNoOutput()).toContain('in the field “reply”')
      expect(whyNoOutput()).not.toContain('folder')
    })
  })

  describe('when it keeps only the numbers', () => {
    const { begin, end } = recording()
    beforeAll(begin)
    afterAll(end)

    test('it says so and names no record', () => {
      expect(whyNoOutput()).toContain('only the numbers')
      expect(JSON.stringify(file('caveman')['files'])).not.toContain('recording.json')
    })
  })
})
