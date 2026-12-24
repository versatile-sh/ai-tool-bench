import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { people, type Person, type Skill } from '../../app/components/people/data.server.ts'
import type { Finding, Measure, Result } from '../../app/components/people/result.ts'
import { testedSkills } from '../../app/components/people/result.server.ts'
import { TestedSkill } from '../../app/components/people/result.tsx'
import type { LanguageId } from '../languages.ts'
import { skillLines } from './index.server.ts'
import { invented } from './invented.ts'
import { llms, llmsFull } from './llms.server.ts'
import { toMarkdown } from './markdown.ts'
import { readerOf } from './reader.ts'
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
      Component: () => createElement(TestedSkill, { person, skill, result: shown, texts: [] }),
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
      expect(page).toContain(`${word[language].toLowerCase()}: ${said}`)
      expect(page).toContain(mark)
      const [measures = '', ...others] = skillFacts(readerOf(language), skill, shown)
      for (const line of others) expect(page).toContain(plain(line).toLowerCase())
      expect(measures).toContain('60')
    }
  })

  test.each(SHOWN)('leaves out no sentence that stands under the verdict: %s', (_, shown) => {
    for (const language of LANGUAGES) {
      const facts = skillFacts(readerOf(language), skill, shown).map((line) => plain(line).toLowerCase())
      const [, under = ''] = pageOf(language, shown, /<div class="sk-answer">.*?<\/p>(.*?)<\/div>/).split(
        '---\n\n',
      )
      const sentences = under.toLowerCase().split('\n').filter(Boolean)
      expect(sentences.length).toBe(facts.length - 1)
      for (const sentence of sentences) expect(facts).toContain(sentence.trim())
    }
  })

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
    const rows = (language: LanguageId, name: string): string[] | undefined =>
      pageOf(language, shown)
        .split('\n')
        .find((line) => line.startsWith(`| ${name} `))
        ?.split(' | ')
    expect(rows('en', 'Price')).toEqual([
      '| Price',
      '$0.100',
      '$0.110 · +10.0% better',
      '$0.120 · +20.0% worse |',
    ])
    expect(rows('en', 'Right')?.slice(1)).toEqual(['60 of 60', '59 of 60', '48 of 60 · worse |'])
    expect(rows('pt-br', 'Preço')?.slice(2)).toEqual([
      'US$ 0,110 · +10,0% melhor',
      'US$ 0,120 · +20,0% pior |',
    ])
    const [english = ''] = skillFacts(readerOf('en'), skill, shown)
    expect(english).toContain('Price $0.100 / $0.110 (better) / $0.120 (worse).')
    const [portuguese = ''] = skillFacts(readerOf('pt-br'), skill, shown)
    expect(portuguese).toContain('(melhor) / US$ 0,120 (pior).')
  })
})

const planned = (name: string): string =>
  `[[evals]]\nskill = "poteto-pstack/${name}"\npromise = "p"\nnumber = "n"\ncase = "c"\njudge = "j"\nsecond = "s"\nsentence = "Rewrite this."\n`

describe('the index and the map', () => {
  const files = trial({
    'skills/catalogue.json': JSON.stringify({
      collections: [{ id: 'poteto-pstack', author: 'Invented (poteto)', url: 'https://example.com/poteto' }],
    }),
    'skills/evals.toml': planned('unslop') + planned('how'),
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

test('a skill has an answer for programs exactly when its page shows a result', () => {
  const known = new Set(people().flatMap(({ skills }) => skills.map(({ name }) => name)))
  const answered = skillLines().flatMap(({ name, tests }) => (tests.length > 0 ? [name] : []))
  expect(answered.toSorted()).toEqual(
    Object.keys(testedSkills())
      .filter((name) => known.has(name))
      .toSorted(),
  )
})
