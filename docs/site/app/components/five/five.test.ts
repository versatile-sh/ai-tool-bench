import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { evalList } from '../../../src/data/evals.server.ts'
import type { Answer, Filled, Row } from '../../../src/data/scorecard.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { resultOf, testedSkills } from '../people/result.server.ts'
import { fiveOfSkill, fiveOfTest } from './data.server.ts'
import { Five } from './five.tsx'
import { rangeOf } from '../score/words.ts'
import { bestOf, fiveOf, type Asked } from './numbers.ts'
import { sentencesOf, verdictWords } from './words.ts'

/** Every published test is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const answer = (more: Partial<Answer> = {}): Answer => ({
  main: 'price',
  change: -20,
  proven: true,
  failed: false,
  lost: false,
  ...more,
})

const row = (id: Filled['id'], values: [number, number], more: Partial<Filled> = {}): Filled => ({
  id,
  sides: [{ value: values[0] }, { value: values[1] }],
  mark: values[1] < values[0] ? 'better' : 'worse',
  proven: false,
  ...more,
})

const right = (values: [number, number], more: Partial<Filled> = {}): Filled => ({
  id: 'right',
  sides: [
    { value: values[0], of: 100 },
    { value: values[1], of: 100 },
  ],
  mark: values[1] > values[0] ? 'better' : values[1] < values[0] ? 'worse' : 'same',
  proven: false,
  held: true,
  ...more,
})

const cheap = row('price', [0.2, 0.16], { proven: true })

const said = (rows: Row[], asked: Asked = {}): string =>
  sentencesOf('en', fiveOf(rows, true, asked), 'invented').join(' ')

const text = (rows: Row[], model = true, page = '/'): string => {
  const of = fiveOf(rows, model, { answer: answer({ main: model ? 'price' : 'read' }) })
  const Page = createRoutesStub([
    { path: '*', Component: () => createElement(Five, { of, name: 'invented' }) },
  ])
  return toMarkdown(renderToStaticMarkup(createElement(Page, { initialEntries: [page] })), () => [])
}

describe('the side that the numbers speak for', () => {
  test('is the tool where the price fell and the right answers held', () => {
    expect(fiveOf([cheap, right([90, 90])], true, { answer: answer() }).verdict).toBe('with')
  })

  test('is never the one with proven fewer right answers, however cheap and fast it is', () => {
    const rows = [
      cheap,
      row('wait', [9000, 900], { proven: true }),
      right([90, 60], { proven: true, held: false }),
    ]
    expect(fiveOf(rows, true, { answer: answer() }).verdict).toBe('without')
  })

  test('is the one with more right answers, and its price is said as the cost', () => {
    const rows = [row('price', [0.1, 0.13], { proven: true }), right([10, 40], { proven: true })]
    const asked = { answer: answer({ change: 30 }) }
    expect(fiveOf(rows, true, asked).verdict).toBe('with')
    expect(said(rows, asked)).toContain('30 more jobs come out right. The cost: a job costs 30% more.')
  })

  test('is nobody while the tool is not proven to beat what people already have', () => {
    const rival = { en: 'the old way', 'pt-br': 'o jeito antigo' }
    const rows = [right([10, 40], { proven: true })]
    expect(fiveOf(rows, true, { rival }).verdict).toBe('open')
    expect(said(rows, { rival })).toContain('So far it does not clearly beat the old way.')
  })

  test('is nothing installed where the tool only made things worse', () => {
    expect(fiveOf([row('wait', [10, 14], { proven: true }), right([9, 9])], true).verdict).toBe('without')
  })

  test('is nobody for a tool that did not prove anything', () => {
    expect(
      fiveOf([row('price', [10, 9]), right([9, 9])], true, { answer: answer({ proven: false }) }).verdict,
    ).toBe('open')
  })
})

describe('a skill that is not proven to help', () => {
  test('has no winner, and what it costs is still said', () => {
    const rows = [row('wait', [10, 14], { proven: true }), right([9, 9])]
    expect(fiveOf(rows, true, { purpose: 'open' }).verdict).toBe('open')
    expect(said(rows, { purpose: 'open' })).toContain('you wait 40% more')
  })
})

describe('the computed sentence', () => {
  test('gives a number only for what is proven and names the rest', () => {
    const rows = [cheap, row('wait', [10, 5], { compared: { interval: [-60, 20] } }), right([90, 90])]
    expect(said(rows, { answer: answer() })).toBe(
      'With invented, a job costs 20% less. The right answers stay as good. No clear difference: wait. Not measured: reasoning, text read and text written.',
    )
  })

  test('says no word about "no clear difference" beside a range that lies on one side', () => {
    const rows = [cheap, row('wait', [12.1, 9.8], { compared: { interval: [-31, -13] } }), right([90, 90])]
    expect(said(rows, { answer: answer() })).toContain('Leans one way, more tests needed: wait.')
    expect(said(rows, { answer: answer() })).not.toContain('No clear difference')
  })

  test('says why a number proves nothing: no clear side, too few tests, or a number that was only counted', () => {
    const rows = [
      row('price', [10, 9], { compared: { interval: [-12, 3] } }),
      row('wait', [10, 9], { unasked: true }),
      row('reasoned', [10, 9]),
      row('read', [10, 9]),
      right([90, 90]),
    ]
    expect(said(rows)).toContain(
      'No clear difference: price. Too few tests to say: reasoning and text read. Only counted: wait.',
    )
    expect(sentencesOf('pt-br', fiveOf(rows, true), 'x').join(' ')).toContain(
      'Sem diferença clara: preço. Poucos testes para dizer: raciocínio e texto lido. Só contado: espera.',
    )
  })

  test('does not count a gain while the right answers may be getting worse', () => {
    const rows = [row('wait', [10, 5], { proven: true, doubt: true }), right([90, 80], { held: false })]
    expect(said(rows)).toContain('That you wait 50% less counts only once the right answers are proven')
  })
})

const open = (interval: [number, number], change: number) =>
  answer({ proven: false, change, typical: change, interval })

describe('a test without a proven change', () => {
  test('is called what the result is called everywhere', () => {
    const rows = [row('price', [100, 98], { compared: { interval: [-4, 2] } }), right([90, 90])]
    const none = fiveOf(rows, true, { answer: open([-4, 2], -2) })
    expect(verdictWords('en', none, 'x')).toBe('No clear difference')
    expect(sentencesOf('en', none, 'x').join(' ')).toContain('No clear difference: price.')
  })

  test('says which way it leans where the range lies almost wholly on one side', () => {
    const rows = [row('price', [100, 118]), right([90, 90])]
    const asked = { answer: open([6, 26], 18) }
    expect(verdictWords('pt-br', fiveOf(rows, true, asked), 'x')).toBe('Provavelmente custa mais')
    expect(said(rows, asked)).toContain(
      'With invented, a job costs 18% more in this test, but more tests are needed to be sure.',
    )
    expect(said(rows, asked)).not.toContain('No clear difference')
  })

  test('names a leaning price in a few words where something else is proven', () => {
    const rows = [
      row('price', [100, 118], { compared: { interval: [6, 26] } }),
      row('wait', [10, 14], { proven: true }),
      right([90, 90]),
    ]
    expect(said(rows, { answer: open([6, 26], 18) })).toBe(
      'With invented, you wait 40% more. Leans one way, more tests needed: price. Not measured: reasoning, text read and text written.',
    )
  })

  test('has the range under a number in place of a label', () => {
    const page = text([cheap, row('wait', [100, 98], { compared: { interval: [-4.6, 2.3] } })])
    expect(page).toContain('\u22124.6% to +2.3%')
  })

  test('has the range of the right answers in points', () => {
    expect(rangeOf('en', { points: [-11.5, 1] })).toBe('\u221212 to +1 points')
    expect(rangeOf('pt-br', { points: [-6.6, 3.5] })).toBe('\u22126,6 a +3,5 pontos')
  })
})

describe('the strip on a page', () => {
  test('says that a number is not measured and never guesses it', () => {
    const page = text([cheap, right([90, 90]), { id: 'wait', why: 'busy' }])
    expect(page).toContain('not measured')
    expect(page).toContain('20% less')
  })

  test('counts reasoning in tokens and says why it has no time', () => {
    expect(text([cheap, row('reasoned', [400, 300])])).toContain('in tokens: its time cannot be told apart')
    expect(text([cheap, row('reasoned', [400, 300])], true, '/pt-br/')).toContain('em tokens')
  })

  test('shows a text without an AI as its length and its facts, with nothing missing', () => {
    const facts = right([90, 90], { id: 'factsRead' })
    const page = text([row('read', [100, 50], { proven: true }), facts], false)
    expect(page).toContain('Length of the text')
    expect(page).toContain('there is 50% less to read')
    expect(page).not.toMatch(/not measured|Price|Wait/)
  })
})

describe('the best tool before anybody points at one', () => {
  test('is a saving without a catch before a larger one with a catch, and never one that lost right answers', () => {
    const tools = [
      { name: 'wrong', answer: answer({ change: -60, failed: true, lost: true, spoiled: true }) },
      { name: 'caught', answer: answer({ change: -40, luck: { p: 0.1, questions: 9 } }) },
      { name: 'clean', answer: answer({ change: -10 }) },
      { name: 'open', answer: answer({ change: -50, proven: false }) },
    ]
    expect(bestOf(tools)?.name).toBe('clean')
    expect(bestOf(tools.slice(0, 1))?.name).toBe('wrong')
    expect(bestOf([])).toBeUndefined()
  })
})

describe('the published tests', () => {
  const all = evalList().flatMap(({ id, tool }) => fiveOfTest(id, tool) ?? [])

  test('all have a strip, and no text test shows a number as missing', () => {
    expect(all.length).toBeGreaterThan(30)
    const texts = all.filter(({ cells }) => cells.length === 2)
    expect(texts.flatMap(({ cells }) => cells).filter(({ state }) => state === 'missing')).toEqual([])
  })

  test('never call a side with proven fewer right answers better', () => {
    for (const { cells, verdict } of all)
      if (cells.some(({ id, state }) => id === 'right' && state === 'worse')) expect(verdict).toBe('without')
  })

  test('say something in both languages', () => {
    for (const five of all)
      for (const language of ['en', 'pt-br'] as const)
        expect(sentencesOf(language, five, 'x').join('').length).toBeGreaterThan(10)
  })
})

describe('the strip of a tested skill', () => {
  const skills = Object.keys(testedSkills())

  test('has the price change and the count of the three sides above it', () => {
    expect(skills.length).toBeGreaterThan(0)
    for (const name of skills) {
      const [five, result] = [fiveOfSkill(name), resultOf(name)]
      const cell = (id: string) => five?.cells.find((one) => one.id === id)
      const price = result?.measures.find(({ kind }) => kind === 'price')
      expect(cell('price')?.change).toBe(price?.typical?.skill)
      const main = result?.totals?.main.sides
      if (main)
        expect(cell('right')?.sides).toEqual([
          { value: main.alone.right, of: main.alone.of },
          { value: main.skill.right, of: main.skill.of },
        ])
    }
  })

  test('names no winner where one plain sentence is proven better', () => {
    for (const name of skills)
      if (resultOf(name)?.findings.versus === 'worse') expect(fiveOfSkill(name)?.verdict).not.toBe('with')
  })

  test('says which change is one of the averages and not of a typical job', () => {
    const five = fiveOf(
      [row('price', [1, 1.3], { mark: 'worse', proven: true }), row('read', [100, 150])],
      true,
      {
        typical: { price: 36.6 },
      },
    )
    expect(five.cells.map(({ id, change, averaged }) => [id, change, averaged]).slice(0, 1)).toEqual([
      ['price', 36.6, undefined],
    ])
    expect(five.cells.find(({ id }) => id === 'read')).toMatchObject({ change: 50, averaged: true })
  })
})
