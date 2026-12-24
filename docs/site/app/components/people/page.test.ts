import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import type { Person, Skill } from './data.server.ts'
import type { Finding, Job, Measure, Result } from './result.ts'
import { TestedSkill } from './result.tsx'
import type { Text } from './texts.server.ts'

const skill: Skill = {
  id: 'poteto/unslop',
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

const text: Text = {
  job: 'tower-clock',
  side: 'skill',
  way: '1',
  ways: [{ id: '1', wrong: false }],
  asked: 'Make it human',
  pages: [
    {
      file: 'label.md',
      stretches: [
        {
          kind: 'changed',
          before: [{ runs: [{ text: 'A ' }, { text: 'crucial', over: true }, { text: ' clock' }] }],
          after: [{ runs: [{ text: 'An old clock' }] }],
        },
      ],
    },
  ],
  notes: { left: [], lost: [], added: [] },
  counts: { kept: { right: 4, of: 4 }, removed: { right: 20, of: 20 } },
  failed: [],
}

const main = (own: number): Measure => ({
  metric: 'overused words left in percent',
  kind: 'share',
  better: 'lower',
  decides: true,
  values: { alone: 30, sentence: 27, skill: own },
  tones: {},
})

const clock: Job = {
  id: 'tower-clock',
  counts: { alone: { right: 6, of: 20 }, sentence: { right: 5.4, of: 20 }, skill: { right: 2, of: 20 } },
  values: { alone: 30, sentence: 27, skill: 10 },
  passed: {},
  failures: [],
}

const complete = (finding: Finding, own: number, more: Partial<Result> = {}): Result => ({
  id: 'skill-unslop',
  findings: { sentence: 'open', skill: finding, versus: 'open' },
  failures: [],
  wins: 10,
  losses: 2,
  promise: { wins: 11, of: 12 },
  measures: [main(own)],
  sessions: 180,
  jobs: [clock],
  links: { record: 'https://example.com/record', test: 'https://example.com/test' },
  ...more,
})

function read(result: Result, page = '/skills'): string {
  const Page = createRoutesStub([
    {
      path: '*',
      Component: () => createElement(TestedSkill, { person, skill, result, text }),
    },
  ])
  return toMarkdown(
    `<main>${renderToStaticMarkup(createElement(Page, { initialEntries: [page] }))}</main>`,
    () => [],
  )
}

describe('the page of a skill with a complete test', () => {
  test('says that it helps, with both numbers', () => {
    const said = read(complete('better', 10))
    expect(said).toContain('It helps: 10.0% of the overused words are left, instead of 30.0%.')
    expect(said).toContain('Average of 60 texts')
    expect(said).not.toContain('promised')
  })

  test('says that it is worse, and which text lost what', () => {
    const failures = [{ check: 'every fact is kept', skill: 12, alone: 0, of: 60, worst: 'tower-clock' }]
    const said = read(complete('worse', 58, { failures }))
    expect(said).toContain('Worse: 58.0% of the overused words are left, instead of 30.0%.')
    expect(said).toMatch(/With the skill, 12 of 60 texts \W*lost a fact\W*; without it, none\. The worst: /)
  })

  test('says what was promised when nothing is proven, in both languages', () => {
    expect(read(complete('open', 28))).toContain(
      'Better in 10 of 12 texts, worse in 2. Before the first session we promised to call it proven only from 11 of 12.',
    )
    expect(read(complete('open', 28), '/pt-br/skills')).toContain('Não comprovado: nenhuma diferença clara.')
  })

  test('calls a first part open and says when it is decided', () => {
    const said = read(complete('open', 28, { first: { pairs: 12, of: 60 }, sessions: 36 }))
    expect(said).toContain('Not decided yet: no clear difference so far.')
    expect(said).toContain('we decide at 60 pairs, 12 so far')
    expect(said).not.toContain('promised')
  })

  test('names one single loss as a fact of one text', () => {
    const failures = [{ check: 'every fact is kept', skill: 1, alone: 0, of: 12, worst: 'tower-clock' }]
    expect(read(complete('open', 28, { failures }))).toMatch(
      /With the skill, one text \W*lost a fact\W*: .+\. Without it, none\./,
    )
  })

  test('keeps every measure of every side, also those behind the slider', () => {
    const price: Measure = {
      metric: 'cost in dollars',
      kind: 'price',
      better: 'lower',
      values: { alone: 0.1, sentence: 0.11, skill: 0.15 },
      tones: { skill: 'bad' },
    }
    const said = read(complete('better', 10, { measures: [main(10), price] }))
    for (const words of ['30.0%', '27.0%', '10.0%', '$0.100', '$0.110', '$0.150', '50.0% more'])
      expect(said).toContain(words)
  })

  test('shows one text before and after right behind the verdict, with what the judge found', () => {
    const said = read(complete('better', 10))
    const places = ['It helps', '4 of 4 facts kept', 'A crucial clock', 'An old clock', '27.0%']
    const found = places.map((words) => said.indexOf(words))
    expect(found).not.toContain(-1)
    expect(found).toEqual(found.toSorted((a, b) => a - b))
  })

  test('says one word for each text and keeps its numbers', () => {
    const said = read(complete('better', 10))
    expect(said).toContain('The label of an old tower clock')
    for (const words of ['Better', '6 of 20', '5.4 of 20', '2 of 20']) expect(said).toContain(words)
  })
})
