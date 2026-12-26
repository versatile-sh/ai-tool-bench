import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { people, type Person, type Skill } from '../../app/components/people/data.server.ts'
import { allRight, type Finding, type Measure, type Result } from '../../app/components/people/result.ts'
import { resultOf, testedSkills } from '../../app/components/people/result.server.ts'
import { TestedSkill } from '../../app/components/people/result.tsx'
import { isRecord } from '../data/stamped.server.ts'
import type { LanguageId } from '../languages.ts'
import { datasetOf } from './dataset.server.ts'
import { fileAt } from './files.server.ts'
import { invented } from './invented.ts'
import { llms, llmsFull } from './llms.server.ts'
import { toMarkdown } from './markdown.ts'
import { readerOf } from './reader.ts'
import { skillFile, skillLines } from './skill-file.server.ts'
import { skillAnswer, skillFacts } from './skill.server.ts'
import { trial } from './trial.ts'

const LANGUAGES: LanguageId[] = ['en', 'pt-br']

const skill: Skill = {
  id: 'poteto-pstack/unslop',
  name: 'unslop',
  promise: 'Rewrites a text.',
  job: 'Texts of a model.',
  judge: 'A program looks for every fact.',
  counts: 'words left',
  second: 'facts kept',
  sentence: 'Rewrite this.',
}
const person: Person = {
  id: 'poteto',
  name: 'poteto',
  short: 'poteto',
  collection: 'plugins',
  url: 'https://example.com',
  skills: [skill],
}

const measure = (metric: string, kind: Measure['kind'], values: [number, number, number]): Measure => ({
  metric,
  kind,
  better: 'lower',
  values: { alone: values[0], sentence: values[1], skill: values[2] },
  tones: {},
})

const passed = (right: number) => ({ passed: right, total: 60 })

const result = (finding: Finding, more: Partial<Result> = {}): Result => ({
  id: 'skill-unslop',
  findings: { sentence: 'open', skill: finding, versus: 'open' },
  failures: [],
  wins: 12,
  losses: 0,
  measures: [
    { ...measure('overused words left in percent', 'share', [30, 27, 10]), decides: true },
    measure('cost in dollars', 'price', [0.1, 0.11, 0.12]),
  ],
  right: { sides: { alone: passed(60), sentence: passed(59), skill: passed(48) }, tones: {} },
  sessions: 180,
  jobs: [],
  links: { record: 'https://example.com/record', test: 'https://example.com/test' },
  ...more,
})

/** The page of a skill as text, without links and marks, and with one kind of quotes; or one part of it. */
function pageOf(language: LanguageId, shown: Result, part = /[^]*/): string {
  const Page = createRoutesStub([
    {
      path: '*',
      Component: () => createElement(TestedSkill, { person, skill, result: shown }),
    },
  ])
  const page = language === 'en' ? '/skills' : '/pt-br/skills'
  const html = renderToStaticMarkup(createElement(Page, { initialEntries: [page] }))
  return plain(toMarkdown(`<main>${part.exec(html)?.at(-1)}</main>`, () => []))
}

const plain = (text: string): string =>
  text
    .replaceAll(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replaceAll(/[“”]/g, '"')
    .replaceAll(/[*_]/g, '')

const lost = (skillTries: number, alone: number, of: number) => [
  { check: 'every fact is kept', skill: skillTries, alone, of, worst: 'tower-clock' },
]

const SHOWN: [string, Result][] = [
  ['a gain', result('better')],
  ['a loss', result('worse', { failures: lost(12, 0, 60) })],
  ['a gain with more mistakes', result('caught', { failures: lost(12, 3, 60) })],
  ['no difference', result('same')],
  [
    'that the jobs were too easy',
    result('same', {
      right: { sides: { alone: passed(60), sentence: passed(60), skill: passed(60) }, tones: {} },
    }),
  ],
  ['nothing proven', result('open', { failures: lost(1, 0, 12) })],
  ['a first part', result('open', { first: { pairs: 12, of: 60 } })],
  ['less than was promised', result('open', { wins: 9, losses: 1, promise: { wins: 11, of: 12 } })],
  [
    'that little was left to do',
    result('open', {
      measures: [{ ...measure('overused words left in percent', 'share', [3, 2, 3]), decides: true }],
      promise: { wins: 11, of: 12 },
    }),
  ],
  ['a gain in a first part', result('better', { first: { pairs: 12, of: 60 } })],
  [
    'a skill that beats the plain sentence',
    result('better', { findings: { sentence: 'open', skill: 'better', versus: 'better' } }),
  ],
  [
    'a plain sentence that beats the skill',
    result('same', { findings: { sentence: 'better', skill: 'same', versus: 'worse' } }),
  ],
]

describe('the answer of a tested skill for programs', () => {
  test.each(SHOWN)('says %s in the words of the page', (_, shown) => {
    for (const language of LANGUAGES) {
      const page = pageOf(language, shown).toLowerCase()
      const { word, sentence } = skillAnswer(skill.name, shown)
      const [said = '', mark = ''] = sentence[language].toLowerCase().split(/(?<=\D)\. |\.$/)
      expect(page).toContain(word[language].toLowerCase())
      expect(page).toContain(said)
      expect(page).toContain(mark)
      const [measures = '', ...others] = skillFacts(readerOf(language), skill, shown)
      for (const line of others) expect(page).toContain(plain(line).toLowerCase())
      expect(measures).toContain('60')
    }
  })

  test.each(SHOWN.filter(([, shown]) => !allRight(shown)))(
    'leaves out no sentence that stands under the verdict: %s',
    (_, shown) => {
      for (const language of LANGUAGES) {
        const facts = skillFacts(readerOf(language), skill, shown).map((line) => plain(line).toLowerCase())
        const under = pageOf(language, shown, /<p class="sk-chips">.*?<\/p>(.*?<\/details>)/)
        const said = skillAnswer(skill.name, shown).sentence[language].toLowerCase()
        const sentences = under
          .toLowerCase()
          .split('\n')
          .filter((line) => line && !/^#* ?(?:why|por quê|---)$/.test(line) && !said.startsWith(line))
        expect(sentences.length).toBe(facts.length - 1)
        for (const sentence of sentences) expect(facts).toContain(sentence.trim())
      }
    },
  )

  test('names every measure with its three sides in one order', () => {
    const [english = ''] = skillFacts(readerOf('en'), skill, result('better'))
    expect(english).toBe(
      'Measures, Claude alone / one plain sentence / the skill: Overused words left 30.0% / 27.0% / 10.0%; Right 60 of 60 / 59 of 60 / 48 of 60; Price $0.100 / $0.110 / $0.120. A difference without a word beside it may be chance.',
    )
    const [portuguese = ''] = skillFacts(readerOf('pt-br'), skill, result('better'))
    expect(portuguese).toStartWith('Medidas, só o Claude / uma frase simples / a skill: ')
    expect(portuguese).toContain('Certos 60 de 60 / 59 de 60 / 48 de 60')
  })

  test('says in words what the page says with colour alone, and so does the page itself as Markdown', () => {
    const [main, price] = result('open').measures
    const { right } = result('open')
    if (!main || !price || !right) throw new Error('no measures')
    const shown = result('open', {
      measures: [main, { ...price, tones: { sentence: 'good', skill: 'bad' } }],
      right: { ...right, tones: { skill: 'bad' } },
    })
    const rows = (language: LanguageId, name: string): string[] =>
      pageOf(language, shown)
        .split(`### ${name}\n`)[1]
        ?.split('\n- ')
        .slice(1, 4)
        .map((line) => line.split('\n')[0]?.split(': ')[1] ?? '') ?? []
    expect(rows('en', 'Price')).toEqual(['$0.100', '$0.110, 10.0% more, better', '$0.120, 20.0% more, worse'])
    expect(rows('en', 'Right answers')).toEqual([
      '60 of 60',
      '59 of 60, 1 fewer',
      '48 of 60, 12 fewer, worse',
    ])
    expect(rows('pt-br', 'Preço').slice(1)).toEqual([
      'US$ 0,110, 10,0% a mais, melhor',
      'US$ 0,120, 20,0% a mais, pior',
    ])
    const [english = ''] = skillFacts(readerOf('en'), skill, shown)
    expect(english).toContain('Price $0.100 / $0.110 (better) / $0.120 (worse).')
    const [portuguese = ''] = skillFacts(readerOf('pt-br'), skill, shown)
    expect(portuguese).toContain('(melhor) / US$ 0,120 (pior).')
  })
})

const planned = (name: string): string =>
  `[[evals]]\nskill = "poteto-pstack/${name}"\npromise = "p"\nnumber = "n"\ncase = "c"\njudge = "j"\nsecond = "s"\nsentence = "Rewrite this."\n`

const PLAN = {
  'skills/catalogue.json': JSON.stringify({
    collections: [{ id: 'poteto-pstack', author: 'Invented (poteto)', url: 'https://example.com/poteto' }],
  }),
  'skills/evals.toml': planned('unslop') + planned('how'),
}

describe('the index and the map', () => {
  const files = trial({
    ...PLAN,
    ...invented({
      id: 'skill-unslop',
      metric: 'overused words left in percent',
      wanted: [10, 10, 10, 10, 10, 10, 10, 10],
      sides: [
        { name: 'no-skill', role: 'baseline', values: [30, 30, 30, 30, 30, 30, 30, 30] },
        { name: 'plain-sentence', role: 'control', values: [30, 30, 30, 30, 30, 30, 30, 30] },
        { name: 'unslop', role: 'candidate', values: [60, 60, 60, 60, 60, 60, 60, 60] },
      ],
      more: { metric_specs: [{ name: 'overused words left in percent', field: 'left_pct' }] },
    }),
  })
  beforeAll(files.begin)
  afterAll(files.end)

  test('give the answer of a skill with a result, and say of the others that there is none', () => {
    const [tested, waiting] = skillLines()
    expect(tested?.tests).toEqual(['skill-unslop'])
    expect(tested?.answer).toMatchObject({ id: 'no', word: { en: 'Worse', 'pt-br': 'Piora' } })
    expect(waiting?.tests).toEqual([])
    expect(waiting?.answer).toHaveProperty('not_measured')
  })

  test('lead to the page of the skill in both languages and in both texts', () => {
    for (const text of [llms('en'), llmsFull('en')]) {
      expect(text).toContain(
        '/skills/poteto/unslop.md): Takes the machine tone out of a text. Worse. 60.0% of',
      )
      expect(text).toContain('/skills/poteto.md): no result yet for how')
      expect(text).not.toContain('## Skills: no result yet')
    }
    expect(llms('pt-br')).toContain('/pt-br/skills/poteto.md): ainda sem resultado para how')
  })
})

/** Two results of one test as one, name by name and entry by entry. */
function joined(first: unknown, second: unknown): unknown {
  if (Array.isArray(first))
    return first.map((one, index) => joined(one, Array.isArray(second) ? second[index] : undefined))
  if (!isRecord(first) || !isRecord(second)) return first
  return {
    ...second,
    ...Object.fromEntries(Object.entries(first).map(([key, one]) => [key, joined(one, second[key])])),
  }
}

/** As many as the page of this skill asks for before it calls a gain proven. */
const TEXTS = 'letter report notice recipe diary guide speech label poster menu song essay'.split(' ')

const measured = (metric: string, values: [number, number, number], more?: object): Record<string, string> =>
  invented({
    id: 'skill-unslop',
    metric,
    names: TEXTS,
    wanted: TEXTS.map(() => 10),
    sides: [
      { name: 'no-skill', role: 'baseline', values: TEXTS.map(() => values[0]) },
      { name: 'plain-sentence', role: 'control', values: TEXTS.map(() => values[1]) },
      { name: 'unslop', role: 'candidate', values: TEXTS.map(() => values[2]) },
    ],
    more,
  })

const RESULT = 'results/skill-unslop.json'

/** Each row, sentence or measure of a text by itself. */
const parts = (text: string): string[] =>
  text.split('\n').flatMap((line) => (line.startsWith('|') ? [line] : line.split(/; |\. | · /)))

const MONEY = /\b(?:prices?|costs?|cheaper|expensive|preços?|custos?|custa|barat[ao]|car[ao])\b/i

const numbersIn = (text: string): number[] =>
  [...text.matchAll(/\d+(?:[.,]\d+)?/g)].map(([number]) => Number(number.replace(',', '.')))

const ofSkills = (text: string): string => text.split('## Skills')[1]?.split('\n## ')[0] ?? ''

describe('a skill that leaves far fewer words and costs more', () => {
  const words = measured('overused words left in percent', [52, 47, 31], {
    metric_specs: [
      { name: 'overused words left in percent', field: 'left_pct' },
      { name: 'cost in dollars', field: 'cost_usd' },
    ],
  })
  const price = measured('cost in dollars', [0.1, 0.11, 0.123])
  const both = joined(JSON.parse(words[RESULT] ?? ''), JSON.parse(price[RESULT] ?? ''))
  const files = trial({ ...PLAN, ...words, [RESULT]: JSON.stringify(both) })
  beforeAll(files.begin)
  afterAll(files.end)

  test('has only its own price beside every word for money, on its page and in every file', () => {
    const shown = resultOf('unslop')
    if (!shown) throw new Error('no result')
    for (const language of LANGUAGES)
      for (const [where, text] of [
        ['page', pageOf(language, shown)],
        ['map', ofSkills(llms(language))],
        ['long map', ofSkills(llmsFull(language))],
      ] as const) {
        const priced = parts(text).filter((part) => MONEY.test(part))
        expect([language, where, priced.length > 0]).toEqual([language, where, true])
        const others = priced.flatMap(numbersIn).filter((one) => ![0.1, 0.11, 0.123, 10, 23].includes(one))
        expect([language, where, others]).toEqual([language, where, []])
      }
    const index = JSON.stringify(skillLines(), undefined, 1)
    expect(index).toContain('31.0% of')
    expect(parts(index).filter((part) => MONEY.test(part))).toEqual([])
    const priced = parts(fileAt('/data/v1/skills/unslop.json')?.body ?? '').filter((part) => MONEY.test(part))
    expect(priced).toHaveLength(1)
    expect(numbersIn(priced[0] ?? '')).toEqual([0.1, 0.11, 10, 0.123, 23])
  })

  test('has a file with every measure and every job on its three sides', () => {
    const file = skillFile('unslop')
    expect(file).toMatchObject({ kind: 'skill', name: 'unslop', tests: ['skill-unslop'] })
    expect(file?.answer).toEqual(skillAnswer('unslop', resultOf('unslop') ?? result('open')))
    expect(file?.result).toMatchObject({
      examples_count: TEXTS.length,
      examples_better: TEXTS.length,
      examples_worse: 0,
      measures: [
        {
          unit: 'per cent',
          decides: true,
          sides: [
            { side: 'alone', value: 52 },
            { side: 'sentence', value: 47, change_points: -5, judged: 'better' },
            { side: 'skill', value: 31, change_points: -21, judged: 'better' },
          ],
        },
        {
          unit: 'dollars',
          decides: false,
          sides: [{ value: 0.1 }, { change_pct: 10, judged: 'worse' }, { change_pct: 23, judged: 'worse' }],
        },
      ],
    })
  })

  test('leads from every job to the page with the text of each side', () => {
    const measuredThere = skillFile('unslop')?.result
    const jobs = measuredThere && 'examples' in measuredThere ? measuredThere.examples : []
    expect(jobs.map(({ id }) => id).toSorted()).toEqual(TEXTS.toSorted())
    for (const { id, sides } of jobs)
      expect(sides.map(({ page }) => page.split('/skills/')[1])).toEqual([
        `poteto/unslop?text=${id}&side=alone`,
        `poteto/unslop?text=${id}&side=sentence`,
        `poteto/unslop?text=${id}`,
      ])
  })

  test('is described as a data set on its page only, with that file', () => {
    for (const page of ['/skills/poteto/unslop', '/pt-br/skills/poteto/unslop'])
      expect(JSON.parse(datasetOf(page) ?? 'null')).toMatchObject({
        '@type': 'Dataset',
        variableMeasured: ['overused words left in percent', 'cost in dollars'],
        distribution: [{ contentUrl: 'https://bench.versatile.sh/data/v1/skills/unslop.json' }],
      })
    for (const page of ['/skills', '/skills/poteto', '/skills/poteto/how', '/skills/somebody/unslop'])
      expect(datasetOf(page)).toBeUndefined()
  })

  test('leaves a skill without a result with its plan and the reason', () => {
    const file = skillFile('how')
    expect(file).toMatchObject({ kind: 'skill', tests: [], author_says: 'p', plan: { job: { en: 'C' } } })
    expect(file?.result).toHaveProperty('not_measured')
    expect(JSON.stringify(file?.result)).toBe(JSON.stringify(file?.answer))
  })
})

test('a skill has an answer for programs exactly when its page shows a result', () => {
  const known = new Set(people().flatMap(({ skills }) => skills.map(({ name }) => name)))
  const answered = skillLines().flatMap(({ name, tests }) => (tests.length > 0 ? [name] : []))
  expect(answered.toSorted()).toEqual(
    Object.keys(testedSkills())
      .filter((name) => known.has(name))
      .toSorted(),
  )
})
