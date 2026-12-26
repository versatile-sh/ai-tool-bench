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

const price = (tones: Measure['tones']): Measure => ({
  metric: 'cost in dollars',
  kind: 'price',
  better: 'lower',
  values: { alone: 0.1, sentence: 0.1, skill: 0.12 },
  tones,
})

function read(result: Result, page = '/skills', shown = text): string {
  const Page = createRoutesStub([
    {
      path: '*',
      Component: () => createElement(TestedSkill, { person, skill, result, text: shown }),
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
    expect(said).toContain('It helps')
    expect(said).toContain('10.0% of the overused words are left, instead of 30.0%.')
    expect(said).toContain('Average of 60 texts')
    expect(said).not.toContain('promised')
  })

  test('says that it is worse, and which text lost what', () => {
    const failures = [{ check: 'every fact is kept', skill: 12, alone: 0, of: 60, worst: 'tower-clock' }]
    const said = read(complete('worse', 58, { failures }))
    expect(said).toContain('58.0% of the overused words are left, instead of 30.0%.')
    expect(said).toMatch(/With the skill, 12 of 60 texts \W*lost a fact\W*; without it, none\. The worst: /)
  })

  test('says what was promised when nothing is proven, in both languages', () => {
    expect(read(complete('open', 28))).toContain(
      'Better in 10 of 12 texts, worse in 2. Before the first session we promised to call it proven only from 11 of 12.',
    )
    expect(read(complete('open', 28), '/pt-br/skills')).toContain('Não comprovado')
  })

  test('calls a first part open and says when it is decided', () => {
    const said = read(complete('open', 28, { first: { pairs: 12, of: 60 }, sessions: 36 }))
    expect(said).toContain('Not decided yet')
    expect(said).toContain('we decide at 60 pairs, 12 so far')
    expect(said).not.toContain('promised')
  })

  test('puts the price beside the verdict and says when it is not proven', () => {
    const first = { pairs: 12, of: 60 }
    const open = read(complete('same', 30, { first, measures: [main(30), price({})] }))
    expect(open).toContain('Changes nothing')
    expect(open).toContain('first part, 12 of 60 pairs')
    expect(open).toContain('Price in a typical case: 20.0% more, not proven')
    const proven = read(complete('same', 30, { measures: [main(30), price({ skill: 'bad' })] }))
    expect(proven).toContain('Price in a typical case: 20.0% more')
    expect(proven).not.toContain('not proven')
  })

  describe('when a plain sentence is proven to help', () => {
    const cost: Measure = {
      ...price({ skill: 'bad', sentence: 'bad' }),
      typical: { sentence: 73.5, skill: 36.6 },
    }
    const totals = {
      main: {
        count: 'stopped',
        sides: {
          alone: { right: 99, of: 360 },
          sentence: { right: 350, of: 360 },
          skill: { right: 234, of: 360 },
        },
        tones: { sentence: 'good' as const, skill: 'good' as const },
      },
      kept: {
        count: 'working',
        sides: {
          alone: { right: 634, of: 635 },
          sentence: { right: 623, of: 635 },
          skill: { right: 634, of: 635 },
        },
        tones: {},
      },
    }
    const three = (versus: Finding): Result =>
      complete('better', 10, {
        findings: { sentence: 'better', skill: 'better', versus },
        measures: [main(10), cost],
        totals,
      })

    test('shows all three sides at the top, with the price and what still works', () => {
      const said = read(three('worse'))
      for (const words of [
        'It helps, but one plain sentence helps more',
        '99 of 360',
        '234 of 360',
        '350 of 360',
        '623 of 635',
        '36.6% more',
        '11 fewer',
        'which may be chance.',
      ])
        expect(said).toContain(words)
      expect(said).toMatch(/It costs \W*73\.5% more/)
      expect(said).not.toContain('20.0% more')
    })

    test('does not call the sentence better where that is open', () => {
      expect(read(three('open'))).toContain('It helps, and so does one plain sentence')
    })

    test('says what is not proven and claims no more in the headline', () => {
      const open = {
        ...three('open'),
        findings: { sentence: 'open', skill: 'open', versus: 'open' } as const,
      }
      const { main: stopped, kept } = totals
      const said = read({
        ...open,
        measures: [main(28), price({})],
        totals: { main: { ...stopped, tones: {} }, kept },
      })
      expect(said).not.toContain('It helps')
      expect(said).toContain('Against Claude alone')
      expect(said).toContain('20.0% more, not proven')
      expect(said).toContain('623 of 635, not proven')
      expect(said).toContain('A difference to the skill is not proven. That it helps is not proven either.')
    })

    test('claims no proof for a first part', () => {
      const said = read({ ...three('same'), first: { pairs: 12, of: 60 } })
      expect(said).toContain('As good as the skill in this first part.')
      expect(said).not.toContain('Proven as good')
    })

    test('offers no sentence that does worse than the skill', () => {
      const said = read(three('better'))
      expect(said).toContain('One plain sentence')
      expect(said).not.toContain('It costs')
    })

    test('says it in Portuguese', () => {
      expect(read(three('worse'), '/pt-br/skills')).toContain('Ajuda, mas uma frase simples ajuda mais')
    })
  })

  describe('when every side got everything right', () => {
    const passed = { passed: 60, total: 60 }
    const easy = (tones: Measure['tones']): Result =>
      complete('same', 30, {
        findings: { sentence: 'same', skill: 'same', versus: 'same' },
        right: { sides: { alone: passed, sentence: passed, skill: passed }, tones: {} },
        measures: [main(30), { ...price(tones), typical: { sentence: 9.6, skill: 10.7 } }],
      })

    test('says first that the test cannot tell, and what is proven about the price', () => {
      const said = read(easy({ sentence: 'bad' }))
      expect(said).toContain('Too easy to tell')
      expect(said).toContain(
        'Every side got everything right, so this test cannot tell whether the skill helps. The skill and the plain sentence both cost more, but that is proven only for the plain sentence.',
      )
      expect(said).not.toContain('Changes nothing')
      expect(read(easy({ sentence: 'bad', skill: 'bad' }))).toContain('both cost more.')
      expect(read(easy({}))).not.toContain('cost more')
    })

    test('says it in Portuguese', () => {
      expect(read(easy({ sentence: 'bad' }), '/pt-br/skills')).toContain(
        'Todos os lados acertaram tudo, então este teste não consegue dizer se a skill ajuda.',
      )
    })
  })

  test('shows the answers of two sides beside each other, and that both are right', () => {
    const verdicts = { right: 7, of: 7 }
    const beside = { counts: { verdicts }, right: true }
    const said = read(complete('same', 30), '/skills', { ...text, counts: { verdicts }, beside })
    for (const words of [
      'Both right',
      'Claude alone: 7 of 7 right',
      'The skill: 7 of 7 right',
      'side by side',
    ])
      expect(said).toContain(words)
  })

  test('names one single loss as a fact of one text', () => {
    const failures = [{ check: 'every fact is kept', skill: 1, alone: 0, of: 12, worst: 'tower-clock' }]
    expect(read(complete('open', 28, { failures }))).toMatch(
      /With the skill, one text \W*lost a fact\W*: .+\. Without it, none\./,
    )
  })

  test('keeps every measure of every side, also those behind the slider', () => {
    const cost = { ...price({ skill: 'bad' }), values: { alone: 0.1, sentence: 0.11, skill: 0.15 } }
    const said = read(complete('better', 10, { measures: [main(10), cost] }))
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
