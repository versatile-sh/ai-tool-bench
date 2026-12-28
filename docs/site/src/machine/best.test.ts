import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { best } from '../../app/components/best/data.server.ts'
import {
  COST_WORDS,
  HURTS,
  JOB_WORDS,
  KNOWN,
  PART_WORDS,
  PLAIN_WORDS,
  QUESTIONS,
  RECORDING_WORDS,
  type Told,
} from '../../app/components/best/words.ts'
import { CEILINGS } from '../data/ceilings.ts'
import { passed } from '../data/choices.ts'
import { ceilings, choiceTable } from '../data/choices.server.ts'
import { suites } from '../suites.ts'
import { fileAt } from './files.server.ts'
import { PASTED } from '../../app/components/select/words.ts'
import { choice, REASONS, tableOf, way } from './invented-best.ts'
import { invented, type InventedSide } from './invented.ts'
import { repository, trial } from './trial.ts'
import { faults } from './validate.ts'

type Found = Record<string, unknown>

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const isFound = (value: unknown): value is Found => typeof value === 'object' && value !== null
const read = (path: string): Found => {
  const parsed: unknown = JSON.parse(fileAt(path)?.body ?? 'null')
  return isFound(parsed) ? parsed : {}
}

const jobs = (): Found[] => {
  const all = read('/data/v1/best.json')['jobs']
  return Array.isArray(all) ? all.filter(isFound) : []
}
const job = (id: string): Found => jobs().find((one) => one['function'] === id) ?? {}

const kind = (name: string, state: string) =>
  Object.assign(
    { name, items: 10, better: 8, examples: 9 },
    { change_pct: -30, ci95_pct: [-40, -20] },
    {
      corrected_p: null,
      state,
    },
  )

const TABLE = {
  ...tableOf([]),
  questions: 4,
  missing: ['Time: for 7 of 8 choices added_ms is null.', 'Nobody tried it on another computer.'],
  pasted: [
    choice('work-not-here', 'read a web page, pasted', 'markdown', 'html-to-markdown', {
      reason: 'named-loss',
      state: 'named_loss',
      loss: { words: 'titles', parts: [{ kind: 'titles', lost: 4, of: 48 }] },
      saving: { test: 'work-not-here', change_pct: -42, examples: 11 },
    }),
    way(
      'work-not-here',
      'read a web page, pasted',
      'no-tags',
      'HTML without its tags, by one line of Perl',
      {},
    ),
  ],
  plain: [
    way('not-on-the-site', 'count lines', 'flags', 'wc -l < file', { reason: 'luck', change_pct: -90 }),
    way('toon-json', 'read a JSON file', 'jq-compact', 'jq -c', {}),
    way('not-on-the-site', 'search in files', 'flags', 'git grep -n --heading', { change_pct: -60 }),
    way('not-on-the-site', 'find files', 'flags', 'find -ls', { reason: 'no-saving', change_pct: 12 }),
  ],
  choices: [
    choice('toon-json', 'read a JSON file', 'toon', 'toon', { reason: 'simpler-way', behind: 'jq-compact' }),
    choice('toon-json', 'read a JSON file', 'jq-compact', 'jq', { whole_jobs: 'agent-sessions' }),
    choice('html-to-markdown', 'read a web page', 'html2markdown', 'html-to-markdown', {
      reason: 'no-quality',
      check: 'information still visible',
      why: 'The output is smaller, but something is lost.',
    }),
    choice('esbuild-minify', 'read a JavaScript file', 'minify', 'esbuild', {
      reason: 'proven',
      state: 'on',
      confirmed_by: 'another-test',
      added_ms: { median: 12.5, p95: 20 },
      kinds: [kind('small: flask', 'on'), kind('large: kubernetes', 'off')],
    }),
    choice('difftastic-diff', 'see what changed in a file', 'difft-inline', 'difftastic', {
      against: 'git-diff',
      reason: 'no-saving',
      change_pct: 10,
    }),
    choice('ast-grep-outline', 'see what a Python file holds', 'outline', 'ast-grep', {
      reason: 'no-quality',
      why: 'The output is smaller, but something is lost.',
    }),
    choice('rtk-commands', undefined, 'rtk', 'rtk', { reason: 'mixed', corrected_p: null }),
    choice('not-on-the-site', 'a job without words', 'x', 'x', {
      reason: 'too-few',
      metric: '',
      change_pct: null,
      ci95_pct: null,
      corrected_p: null,
    }),
  ],
}

const side = (name: string, role: InventedSide['role'], value: number, kept?: number[]): InventedSide => ({
  name,
  role,
  values: [value, value],
  ...(kept && { kept }),
})

const RAW = side('raw', 'baseline', 1000)

/** The tests that the table chooses from, with invented numbers. */
const TESTS = {
  ...invented({
    id: 'toon-json',
    wanted: [30, 30],
    sides: [RAW, side('jq-compact', 'control', 845), side('toon', 'candidate', 830)],
  }),
  ...invented({
    id: 'html-to-markdown',
    wanted: [845, 845],
    sides: [RAW, side('html2markdown', 'candidate', 280, [845, 826])],
  }),
  ...invented({ id: 'esbuild-minify', wanted: [30, 30], sides: [RAW, side('minify', 'candidate', 600)] }),
  ...invented({
    id: 'difftastic-diff',
    wanted: [30, 30],
    sides: [side('git-diff', 'baseline', 1000), side('difft-inline', 'candidate', 1340)],
  }),
  ...invented({
    id: 'ast-grep-outline',
    wanted: [400, 295],
    sides: [RAW, side('outline', 'candidate', 80, [370, 271])],
  }),
  ...invented({ id: 'rtk-commands', wanted: [30, 30], sides: [RAW, side('rtk', 'candidate', 900)] }),
}

/** Every tool that the list waits for and that no test of the trial has. */
const UNTESTED = suites
  .flatMap(({ awaited }) => Object.keys(awaited))
  .filter((tool) => !TABLE.choices.some((one) => one.tool === tool))

const WHOLE_JOBS = [
  {
    test: 'work-esbuild-repo',
    jobs: 'made for reading JavaScript',
    sessions: 5,
    read_pct: 61,
    most_pct: 12.5,
    without_a_way: [],
  },
  {
    test: 'agent-sessions',
    usual: true,
    jobs: 'for no command in particular',
    sessions: 7,
    read_pct: 30.4,
    most_pct: 3,
    parts: { read_pct: 30.7, written_pct: 12, beginning_pct: 48.3, reasoning_pct: 9 },
    with_gift: {
      most_pct: 4.4,
      parts: { read_pct: 44, written_pct: 17, beginning_pct: 26, reasoning_pct: 13 },
    },
    without_a_way: [
      { command: 'cat', pct: 20 },
      { command: 'sed', pct: 8.5 },
    ],
  },
  { test: 'not-on-the-site', jobs: 'made for nothing', sessions: 3, read_pct: 9.5, most_pct: 0.4 },
]

describe('which tool is best for which job', () => {
  const { begin, end } = trial({
    ...TESTS,
    'results/best.json': JSON.stringify(TABLE),
    [CEILINGS]: JSON.stringify(WHOLE_JOBS),
  })
  beforeAll(begin)
  afterAll(end)

  test('keeps to the published schema, and the index names it', () => {
    const { addresses } = read('/data/v1/index.json')
    expect(addresses).toMatchObject({ best: expect.stringContaining('/data/v1/best.json') })
    expect(faults(read('/data/v1/best.json'), read('/data/v1/schema.json'))).toEqual([])
    expect(faults(read('/data/v1/index.json'), read('/data/v1/schema.json'))).toEqual([])
  })

  test('holds what is done with a pasted text apart from the jobs of a command', () => {
    expect(read('/data/v1/best.json')['pasted']).toMatchObject([
      { function: 'read a web page, pasted', tool: 'html-to-markdown', state: 'named_loss' },
      { function: 'read a web page, pasted', way: { en: 'Text without tags' } },
    ])
    expect(jobs().map((one) => one['function'])).not.toContain('read a web page, pasted')
  })

  test('says how much a whole job can save at most, by its usual jobs and with every recording', () => {
    expect(read('/data/v1/best.json')).toMatchObject({
      whole_jobs_at_most: {
        says: {
          en: '3.0% is the most that all shorter ways without a loss, together, can take off the price of a usual job with Claude.',
          'pt-br':
            '3,0% é o máximo que todos os jeitos mais curtos sem perda, juntos, tiram do preço de uma tarefa comum com o Claude.',
        },
        because: {
          en: expect.stringMatching(
            /^Half of that price is .+ What Claude reads is 31%: up to 20% through cat and up to 8\.5% through sed\. .+ With a subscription, what Claude Code sends before it starts is 26\.0% of the price within an hour of another session in the same folder\.$/,
          ),
        },
        recordings: [
          {
            test: 'work-esbuild-repo',
            usual_jobs: false,
            saved_at_most_pct: 12.5,
            price_parts_pct: { not_measured: { en: expect.stringContaining('Nobody counted') } },
            soon_after_another_session: { not_measured: { en: expect.stringContaining('Nobody counted') } },
            no_shorter_way: [],
          },
          {
            test: 'agent-sessions',
            usual_jobs: true,
            sessions: 7,
            read_pct: 30.7,
            saved_at_most_pct: 3,
            price_parts_pct: { read: 30.7, written: 12, beginning: 48.3, reasoning: 9 },
            soon_after_another_session: {
              saved_at_most_pct: 4.4,
              price_parts_pct: { beginning: 26 },
            },
            no_shorter_way: [{ command: 'cat', at_most_pct: 20 }, { command: 'sed' }],
          },
          { test: 'not-on-the-site', name: { en: 'made for nothing', 'pt-br': 'made for nothing' } },
        ],
        counted_in: expect.stringContaining('/docs/FUNCTIONS.md#'),
      },
    })
    const [en = '', pt = ''] = ['/llms.txt', '/pt-br/llms.txt'].map((path) => fileAt(path)?.body)
    expect(en).toContain('\n3.0% is the most that all shorter ways without a loss, together,')
    expect(en).toContain(' In other jobs: made for reading JavaScript 12.5%, made for nothing 0.4%. ')
    expect(en).toContain(
      ' With a subscription, what Claude Code sends before it starts is 26.0% of the price within an hour of another session in the same folder.\n',
    )
    expect(pt).toContain(' Em outras tarefas: feitas para ler JavaScript 12,5%, ')
  })

  test('is proven only by the word of the benchmark', () => {
    expect(job('read a JavaScript file')).toMatchObject({
      answer: { id: 'proven' },
      proven: [{ tool: 'esbuild', state: 'on', reason: 'proven', questions_passed: 12 }],
    })
    expect(jobs().filter(({ answer }) => isFound(answer) && answer['id'] === 'proven')).toHaveLength(1)
  })

  test('names the kinds of example that a proven tool leaves out', () => {
    expect(job('read a JavaScript file')).toMatchObject({
      proven: [
        {
          why: {
            en: expect.stringMatching(/stay as good\. Not clear for: a large repository \(Kubernetes\)\.$/),
            'pt-br': expect.stringMatching(/ Não é claro para: um repositório grande \(Kubernetes\)\.$/),
          },
          kinds: [
            { id: 'small: flask', state: 'on', examples: 10, examples_less: 8, independent_examples: 9 },
            { id: 'large: kubernetes', state: 'off', corrected_p: { not_measured: {} } },
          ],
        },
      ],
    })
  })

  test('names the closest tool and what is missing first', () => {
    expect(job('read a JSON file')).toMatchObject({
      answer: { id: 'none-proven' },
      proven: [],
      closest: {
        tool: 'jq',
        reason: 'candidate',
        questions_passed: 9,
        metric: 'tokens',
        change_pct: -15.5,
        typical_change_pct: -30,
        missing: { en: 'A test in which Claude does whole jobs without and with it.' },
      },
    })
  })

  test('counts what is lost as the page of the test does', () => {
    expect(job('read a web page')).toMatchObject({
      answer: { id: 'saves-with-loss' },
      closest: { not_measured: { en: expect.stringContaining('makes the work worse') } },
      choices: [
        {
          facts: { kept: 1671, of: 1690 },
          why: {
            en: '72% less to read, but 19 of 1,690 titles and links are lost.',
            'pt-br': '72% menos para ler, mas 19 de 1.690 títulos e links se perdem.',
          },
        },
      ],
    })
  })

  test('says that nothing saves where the only tool makes the text longer', () => {
    expect(job('see what changed in a file')).toMatchObject({
      answer: { id: 'nothing-saves' },
      closest: { not_measured: {} },
      choices: [{ tool: 'difftastic', why: { en: '34% more to read.' } }],
    })
  })

  test('leaves a job open while there are too few examples to say', () => {
    expect(job('a job without words')).toMatchObject({
      answer: { id: 'none-proven' },
      closest: { tool: 'x', why: { en: 'Only 9 independent examples, too few to say.' } },
    })
  })

  test('says why a number is missing, also for a test without a page', () => {
    const [alone] = [job('a job without words')['choices']].flat()
    expect(alone).toMatchObject({
      metric: { not_measured: {} },
      change_pct: { not_measured: {} },
      typical_change_pct: { not_measured: {} },
      corrected_p: { not_measured: {} },
      facts: { not_measured: {} },
      pages: { not_measured: {} },
    })
  })

  test('keeps tests of several jobs and tools without a test apart', () => {
    const { mixed, not_tested: waiting } = read('/data/v1/best.json')
    expect(mixed).toMatchObject([{ tool: 'rtk', test: 'rtk-commands', state: 'off' }])
    for (const tool of UNTESTED)
      expect(waiting).toContainEqual(
        expect.objectContaining({ tool, answer: { id: 'not-tested', word: KNOWN['not-tested'] } }),
      )
  })

  test('starts with the ways that need no tool, what helps most first and only those that save', () => {
    expect(read('/data/v1/best.json')).toMatchObject({
      without_a_tool: [
        {
          function: 'search in files',
          command: 'grep',
          answer: { id: 'none-proven', word: { en: 'Shorter output, whole job not tested yet' } },
          ways: [{ way: { en: 'git grep -n --heading' }, state: 'off', pages: { not_measured: {} } }],
        },
        {
          function: 'read a JSON file',
          ways: [{ way: { en: 'jq -c' }, change_pct: -15.5, whole_jobs: { not_measured: {} } }],
        },
        {
          function: 'count lines',
          ways: [
            {
              way: { en: 'wc -l < file', 'pt-br': 'wc -l < arquivo' },
              why: { en: '90% less to read, but among 4 comparisons one can look good by luck.' },
            },
          ],
        },
      ],
    })
    const map = fileAt('/pt-br/llms.txt')?.body ?? ''
    expect(map).toContain(
      'Sem instalar nada:\n\n- Procurar em arquivos: `git grep -n --heading` no lugar de `grep`. 60% menos para ler, e nada se perde. Saída mais curta, tarefa inteira ainda sem teste. Falta: um teste',
    )
    expect(map.indexOf('`wc -l < arquivo`')).toBeLessThan(map.indexOf('Com uma ferramenta:'))
  })

  test('names the way itself where a tool is not proven better than it', () => {
    expect(job('read a JSON file')['choices']).toMatchObject([
      { tool: 'jq' },
      {
        tool: 'toon',
        behind: 'jq-compact',
        why: { en: expect.stringMatching(/, but jq -c may do as well\.$/) },
      },
    ])
  })

  test('colours a loss and a proven change, a small loss in yellow, and never a doubt or a trifle', () => {
    const table = best()
    expect(best() === table).toBe(true)
    const rows = [table?.plain ?? [], table?.jobs ?? []].flat().flatMap((one) => one.rows)
    const colours = (name: string) =>
      rows.find((row) => row.name === name)?.tinted.map(({ tone, text }) => [tone, text.en])
    expect(colours('jq -c')).toEqual([['good', '16%']])
    expect(colours('git grep -n --heading')).toEqual([])
    expect(colours('wc -l < file')).toEqual([])
    expect(colours('html-to-markdown')).toEqual([['even', '72%']])
    expect(colours('ast-grep')).toEqual([
      ['even', '92%'],
      ['even', 'some names are lost (54 of 695)'],
    ])
    expect(colours('difftastic')).toEqual([['bad', '34%']])
    expect(colours('TOON')).toEqual([
      ['good', '17%'],
      [undefined, 'jq -c'],
    ])
    for (const { why, tinted } of rows)
      for (const { text } of tinted)
        for (const language of ['en', 'pt-br'] as const) {
          expect(why[language]).toContain(text[language])
          expect(why[language].length).toBeGreaterThan(text[language].length + 10)
        }
  })

  test('says in plain words that times are missing, and keeps a sentence that it has no words for', () => {
    const { still_open: open } = read('/data/v1/best.json')
    expect(open).toMatchObject([
      {
        en: 'Still to measure: how long some of the tools take to answer.',
        'pt-br': 'Falta medir: quanto tempo algumas ferramentas demoram para responder.',
      },
      { en: 'Nobody tried it on another computer.', 'pt-br': 'Nobody tried it on another computer.' },
    ])
    expect(fileAt('/llms.txt')?.body).toContain('- Nobody tried it on another computer.')
  })

  test('stands in the map for AIs with the same sentence, in both languages', () => {
    const line =
      '- Read a JSON file: shorter output, whole job not tested yet. Closest: jq 1.0.0 (removes JSON spacing). 16% less to read'
    expect(fileAt('/llms.txt')?.body).toContain(line)
    expect(fileAt('/pt-br/llms.txt')?.body).toContain(
      '- Ler um arquivo JSON: saída mais curta, tarefa inteira ainda sem teste.',
    )
  })
})

const waiting = (name: string, waits: string) =>
  way('not-on-the-site', 'whole jobs', name, name, { ours: true, reason: 'ours-waits', waits })

describe('a way of our own that waits', () => {
  const { begin, end } = trial({
    ...TESTS,
    'results/best.json': JSON.stringify({
      ...TABLE,
      plain: [waiting('later', 'second recording'), waiting('yours', 'person')],
    }),
    [CEILINGS]: JSON.stringify(WHOLE_JOBS),
  })
  beforeAll(begin)
  afterAll(end)

  test('says for what, and never that it is proven', () => {
    expect(faults(read('/data/v1/best.json'), read('/data/v1/schema.json'))).toEqual([])
    expect(read('/data/v1/best.json')).toMatchObject({
      without_a_tool: [
        {
          ways: [
            {
              state: 'off',
              reason: 'ours-waits',
              waits: 'second recording',
              word: {
                en: 'Not on yet, one more recording first',
                'pt-br': 'Ainda desligado, falta uma gravação',
              },
            },
            {
              state: 'off',
              reason: 'ours-waits',
              waits: 'person',
              word: { en: 'Your choice', 'pt-br': 'Você decide' },
            },
          ],
        },
      ],
    })
  })
})

describe('before anybody has counted what a whole job can save', () => {
  const { begin, end } = trial({ ...TESTS, 'results/best.json': JSON.stringify(TABLE), [CEILINGS]: '[]' })
  beforeAll(begin)
  afterAll(end)

  test('the JSON says so, and the page and the map say nothing about it', () => {
    expect(faults(read('/data/v1/best.json'), read('/data/v1/schema.json'))).toEqual([])
    expect(read('/data/v1/best.json')).toMatchObject({
      whole_jobs_at_most: { not_measured: { en: expect.stringContaining('Nobody counted yet') } },
    })
    expect(best()).toMatchObject({ limit: undefined })
    expect(fileAt('/llms.txt')?.body).not.toContain('is the most that all shorter ways')
  })
})

/** What every case file of the repository says in the place that the pattern finds. */
const inCases = (pattern: RegExp): string[] =>
  readdirSync(join(repository, 'cases'))
    .map((name) => join(repository, 'cases', name, 'case.toml'))
    .flatMap((path) => (existsSync(path) ? (pattern.exec(readFileSync(path, 'utf8'))?.[1] ?? []) : []))

const passedAt = (reason: string): number => passed({ reasons: REASONS }, { reason })

describe('the words of the table', () => {
  const { choices, plain, reasons } = choiceTable() ?? { choices: [], plain: [], reasons: [] }

  test('cover every question of the rule', () => {
    expect(Object.keys(QUESTIONS)).toEqual(REASONS.slice(0, -1))
    for (const reason of reasons.slice(0, -1)) expect(Object.keys(QUESTIONS)).toContain(reason)
  })

  test('count for a tool of somebody else only the questions that it gets', () => {
    expect(['candidate', 'better-side', 'proven', 'named-loss'].map(passedAt)).toEqual([9, 11, 12, 4])
    expect(['ours-fewer-right', 'ours-not-beside', 'ours-waits'].map(passedAt)).toEqual([11, 11, 12])
  })

  test('cover every job of a pasted text', () => {
    for (const { job: id = '' } of choiceTable()?.pasted ?? []) expect(Object.keys(PASTED)).toContain(id)
  })

  test('cover every job of the results and the case files', () => {
    const chosen = choices.flatMap(({ job: id }) => id ?? [])
    for (const id of inCases(/^function = "(.+)"$/m).concat(chosen))
      expect(Object.keys(JOB_WORDS)).toContain(id)
  })

  test('cover every recording in which it was counted what a whole job can save', () => {
    for (const { test: id } of ceilings()) expect(Object.keys(RECORDING_WORDS)).toContain(id)
  })

  test('cover every way without a tool that holds an ordinary word', () => {
    const ways = inCases(/^plain = "(.+)"$/m).concat(plain.flatMap((one) => one.plain ?? []))
    const spoken = ways.filter((one) => /\b(a|in|of|the|to|with|without|file|folder)\b/.test(one))
    for (const one of spoken) expect(Object.keys(PLAIN_WORDS)).toContain(one)
  })

  test('cover every kind of example and every cost without a number', () => {
    for (const { name } of choices.flatMap(({ parts }) => parts))
      expect(Object.keys(PART_WORDS)).toContain(name)
    const costs = choices.flatMap(({ notCounted }) => notCounted ?? [])
    for (const cost of inCases(/not_counted = "([^"]+)"/).concat(costs))
      expect(Object.keys(COST_WORDS)).toContain(cost)
  })

  test.each<[reason: string, more: Partial<Told>, said: string]>([
    [
      'first-part',
      { first: { pairs: 50, of: 135 } },
      '12% cheaper so far, but only a first part is recorded, 50 of 135 pairs.',
    ],
    [
      'first-part',
      { change: undefined, first: { pairs: 50, of: 135 } },
      'No clear saving so far: 50 of 135 pairs recorded.',
    ],
    ['first-part', { change: undefined }, 'No clear saving so far: only a first part is recorded.'],
    ['no-quality', { loss: 'proven' }, '12% cheaper, but the work gets worse.'],
    ['no-quality', { loss: 'open' }, '12% cheaper, but it may make more mistakes.'],
    [
      'loses-in-whole-jobs',
      { check: 'cost per right result' },
      '12% cheaper, but in whole jobs with Claude it costs more.',
    ],
    [
      'loses-in-whole-jobs',
      { check: 'total time in ms' },
      '12% cheaper, but in whole jobs with Claude it takes longer.',
    ],
    [
      'loses-in-whole-jobs',
      { check: 'right answer' },
      '12% cheaper, but in whole jobs with Claude the work gets worse.',
    ],
    ['candidate', {}, '12% cheaper, and the work stays as good.'],
    [
      'not-held-in-whole-jobs',
      { right: { with: 125, without: 132, of: 140 } },
      '12% cheaper, but of 140 whole jobs with Claude 125 were right with the tool and 132 without it, which does not exclude a loss.',
    ],
  ])('speak of a price as a price: %s %o', (reason, more, said) => {
    const told: Told = { change: -12, metric: 'cost in dollars', examples: 9, questions: 4, ...more }
    const why = QUESTIONS[reason]?.why('en', told, (en) => en)
    expect(why).toBe(said)
    expect(why).toContain(HURTS[reason]?.('en', told, (en) => en) ?? '')
  })

  test('say of a named loss what whole jobs saved and what the text alone loses', () => {
    const parts = [
      { kind: 'titles', lost: 4, of: 48 },
      { kind: 'link addresses', lost: 12, of: 568 },
      { kind: 'paragraph starts', lost: 1, of: 1 },
    ]
    const named = { test: 'work-pages', change: -42, examples: 11, parts }
    const told: Told = { named, examples: 7, questions: 4 }
    expect(QUESTIONS['named-loss']?.why('en', told, (en) => en)).toBe(
      '11 jobs with Claude cost 42% less together and were as good. The text alone loses 4 of 48 titles, 12 of 568 link addresses and 1 of 1 paragraph start.',
    )
  })
})
