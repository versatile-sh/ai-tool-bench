import { describe, expect, test } from 'bun:test'
import type { Answer } from '../../../src/data/scorecard.ts'
import { rangeWords, testedWords, typicalWords } from './tested-words.ts'
import { answerWords, headlineOf, sentence, sentenceOf } from './words.ts'

const JOBS = { en: 'jobs', 'pt-br': 'tarefas' }
const PAGES = { en: 'pages', 'pt-br': 'páginas' }

const answer = (part: Partial<Answer>): Answer => ({
  main: 'price',
  change: -4,
  proven: false,
  failed: false,
  lost: false,
  ...part,
})

const labels = (part: Partial<Answer>): [string, string] => {
  const { en, 'pt-br': pt } = headlineOf(answer(part))
  return [en, pt]
}

describe('the label of each situation', () => {
  test('(a) tested, no clear difference', () => {
    expect(labels({ typical: -2, interval: [-4.6, 2.3] })).toEqual([
      'No clear difference',
      'Sem diferença clara',
    ])
  })

  test('(b) tested, and it leans to one side', () => {
    const less = { typical: -4, interval: [-7.5, -0.6] } satisfies Partial<Answer>
    const more = { change: 4, typical: 4, interval: [0.6, 7.5] } satisfies Partial<Answer>
    expect(labels(less)).toEqual(['Probably saves', 'Provavelmente economiza'])
    expect(labels(more)).toEqual(['Probably costs more', 'Provavelmente custa mais'])
    expect(labels({ ...less, main: 'read' })).toEqual(['Probably shorter', 'Provavelmente encurta'])
    expect(labels({ ...more, main: 'read' })).toEqual(['Probably longer', 'Provavelmente alonga'])
  })

  test('(c) a proven saving whose work is not shown to stay as good', () => {
    const saving = { change: -20, proven: true, doubt: true }
    expect(labels(saving)).toEqual(['Saves, but may make more mistakes', 'Economiza, mas pode errar mais'])
    expect(answerWords(answer(saving)).en).toBe('Saves, but may make more mistakes')
  })

  test('(d) too few examples', () => {
    expect(labels({ change: 35, few: true })).toEqual(['Too few tests to say', 'Poucos testes para dizer'])
  })

  test('(e) a shorter text whose tool never did a whole job', () => {
    expect(labels({ main: 'read', change: -30, proven: true, textOnly: true })).toEqual([
      'Shorter output, whole job not tested yet',
      'Saída mais curta, tarefa inteira ainda sem teste',
    ])
  })
})

describe('the sentence beside the label', () => {
  test('a result that leans says that more tests are needed', () => {
    const leaning = answer({ typical: -4, interval: [-7.5, -0.6], conflict: 'verdict' })
    expect(sentence(sentenceOf('en', leaning, 'facts'))).toBe(
      'Each job is 4% cheaper in this test, but more tests are needed to be sure.',
    )
    expect(sentence(sentenceOf('pt-br', leaning, 'fatos'))).toBe(
      'Cada tarefa fica 4% mais barata neste teste, mas faltam testes para ter certeza.',
    )
  })

  test('with too few jobs it says that these may be chance', () => {
    expect(sentence(sentenceOf('en', answer({ change: 35, few: true }), 'facts'))).toBe(
      'Each job is 35% more expensive, but with so few jobs that may be chance.',
    )
  })
})

describe('testedWords', () => {
  test('counts jobs and sessions with Claude', () => {
    expect(testedWords('en', { examples: 60, sessions: 1240 }, JOBS)).toBe(
      'Tested in 60 jobs, 1,240 sessions with Claude.',
    )
    expect(testedWords('pt-br', { examples: 60, sessions: 1240 }, JOBS)).toBe(
      'Testamos em 60 tarefas, 1.240 sessões com o Claude.',
    )
  })

  test('says it where no AI ran', () => {
    expect(testedWords('en', { examples: 63, sessions: 0 }, PAGES)).toBe('Tested on 63 pages, without an AI.')
    expect(testedWords('pt-br', { examples: 63, sessions: 0 }, PAGES)).toBe('Testamos em 63 páginas, sem IA.')
  })
})

describe('rangeWords', () => {
  const jobs = { en: 'A typical job', 'pt-br': 'Uma tarefa típica' }

  test('goes from one side to the other in plain words', () => {
    expect(rangeWords('en', 'price', jobs, [-2.71, 1.84])).toBe(
      'A typical job: from 2.7% cheaper to 1.8% more expensive.',
    )
    expect(rangeWords('pt-br', 'price', jobs, [-2.71, 1.84])).toBe(
      'Uma tarefa típica: de 2,7% mais barata a 1,8% mais cara.',
    )
  })

  test('names one side once, the smaller change first', () => {
    expect(rangeWords('en', 'price', jobs, [-7.5, -0.6])).toBe('A typical job: 0.6% to 7.5% cheaper.')
    expect(rangeWords('en', 'read', jobs, [21.9, 31.5])).toBe('A typical job: 22% to 32% longer.')
    expect(rangeWords('pt-br', 'read', jobs, [-31.5, -21.9])).toBe('Uma tarefa típica: de 22% a 32% menor.')
  })

  test('an end at zero is no change, and so is a range without a length', () => {
    expect(rangeWords('en', 'price', jobs, [-5, 0])).toBe('A typical job: from no change to 5% cheaper.')
    expect(rangeWords('en', 'price', jobs, [0.01, 5])).toBe(
      'A typical job: from no change to 5% more expensive.',
    )
    expect(rangeWords('en', 'read', jobs, [0, 0])).toBe('A typical job: no change.')
    expect(rangeWords('pt-br', 'price', jobs, [-5, 0])).toBe(
      'Uma tarefa típica: de nenhuma mudança a 5% mais barata.',
    )
  })

  test('there is none without a range', () => {
    expect(rangeWords('en', 'price', jobs, undefined)).toBeUndefined()
  })
})

describe('typicalWords', () => {
  const jobs = { en: 'A typical job', 'pt-br': 'Uma tarefa típica' }
  const files = { en: 'A typical file', 'pt-br': 'Um arquivo típico' }

  test('says what is ruled out where both ends are near to no change', () => {
    const near = answer({ interval: [-2.71, 1.84] })
    expect(typicalWords('en', near, jobs)).toBe(
      'A typical job: no saving above 2.7%, no extra cost above 1.8%.',
    )
    expect(typicalWords('pt-br', near, jobs)).toBe(
      'Uma tarefa típica: nenhuma economia acima de 2,7%, nenhum custo extra acima de 1,8%.',
    )
  })

  test('keeps the range and names the one near end where the other is far', () => {
    const wide = answer({ main: 'read', interval: [-27.4, 1.3] })
    expect(typicalWords('en', wide, files)).toBe(
      'A typical file: from 27% shorter to 1.3% longer. Not more than 1.3% longer.',
    )
    expect(typicalWords('pt-br', wide, files)).toBe(
      'Um arquivo típico: de 27% menor a 1,3% maior. No máximo 1,3% maior.',
    )
  })

  test('gives the range alone where nothing is ruled out, and beside a verdict', () => {
    expect(typicalWords('en', answer({ interval: [-54, 28] }), jobs)).toBe(
      'A typical job: from 54% cheaper to 28% more expensive.',
    )
    expect(typicalWords('en', answer({ proven: true, interval: [-6, -2] }), jobs)).toBe(
      'A typical job: 2% to 6% cheaper.',
    )
  })
})
