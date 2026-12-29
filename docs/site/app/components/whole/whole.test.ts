import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import type { Case, Paired, QualityVerdict, Verdict } from '../../../src/data/model.ts'
import { readStart, readWhole, type Ending, type Whole } from './data.server.ts'
import { WholeRow } from './whole.tsx'

type Played = {
  price?: [Verdict, number]
  right?: [QualityVerdict, number]
  provisional?: string
  /** What a job of each kind costs without and with our program, in dollars. */
  kinds?: Record<string, [number, number]>
}

const paired = ([verdict, totalChange]: [Verdict, number]): Paired => ({
  n: 40,
  dropped: 0,
  independent: 10,
  verdict,
  totalChange,
})

const costing = (n: number, [without, own]: [number, number]): Paired =>
  Object.assign(paired(['improves', -40]), { n, referenceTotal: n * without, candidateTotal: n * own })

/** A made-up result of the test; only what the row reads is in it. */
const played = ({
  price = ['improves', -30],
  right = ['held', 36],
  provisional,
  kinds = {},
}: Played): Pick<Case, 'comparisons' | 'harness'> => ({
  harness: { independent: false, provisional },
  comparisons: [
    {
      arm: 'setsuzoku',
      against: 'nothing',
      metrics: {
        'cost in dollars': kinds.all ? costing(40, kinds.all) : paired(price),
        'cost right after another session in dollars': paired(['not proven', -4]),
      },
      outcomes: [
        {
          name: 'right',
          reference: { passed: 36, total: 40, pct: 90 },
          candidate: { passed: right[1], total: 40, pct: 90 },
          difference: 0,
          verdict: right[0],
        },
      ],
      groups: Object.entries(kinds)
        .filter(([name]) => name !== 'all')
        .map(([name, cost]) => {
          const same = Math.abs(cost[1] / cost[0] - 1) < 0.01
          const metric = Object.assign(
            costing(20, cost),
            same && { verdict: 'not proven', totalChange: 100 * (cost[1] / cost[0] - 1) },
          )
          return { name, metrics: { 'cost in dollars': metric } }
        }),
    },
  ],
})

const shown = (of: (Whole | undefined)[], at = '/') =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [at] },
      createElement(WholeRow, { of: of.filter((one) => one !== undefined) }),
    ),
  )

const drawn = (of: Played, at = '/') => shown([readWhole(played(of), '/the-test')], at)

/** The row with a made-up second test of the smaller start in it. */
const beside = (right: Played['right'], at = '/') => {
  const again = played({ price: ['improves', -21.4], right })
  const [own] = again.comparisons
  if (own) own.arm = 'gentle'
  const all = readWhole(played({}), '/the-test')
  const of = all && {
    ...all,
    startAlone: readStart(again, '/the-start', { change: 1.3, range: [-2.3, 5.4], calculated: true }),
  }
  return shown([of], at)
}

const endings: { ending: Ending; of: Played; tone: string; en: string; pt: string }[] = [
  { ending: 'cheaper', of: {}, tone: 'good', en: 'and the work held up', pt: 'e o trabalho se manteve' },
  {
    ending: 'cheaper',
    of: { right: ['better', 39] },
    tone: 'good',
    en: '30% cheaper',
    pt: '30% mais barato',
  },
  { ending: 'risky', of: { right: ['held', 35] }, tone: 'even', en: 'may make more', pt: 'pode errar mais' },
  { ending: 'risky', of: { right: ['not proven', 36] }, tone: 'even', en: 'may make', pt: 'pode errar' },
  {
    ending: 'open',
    of: { price: ['not proven', -8] },
    tone: 'even',
    en: 'No saving',
    pt: 'Nenhuma economia',
  },
  {
    ending: 'dearer',
    of: { price: ['worsens', 12] },
    tone: 'bad',
    en: '12% more expensive',
    pt: '12% mais caro',
  },
  { ending: 'lost', of: { right: ['worse', 20] }, tone: 'bad', en: 'Fewer jobs', pt: 'Menos tarefas certas' },
  {
    ending: 'lost',
    of: { price: ['worsens', 12], right: ['worse', 20] },
    tone: 'bad',
    en: 'Fewer jobs',
    pt: 'Menos tarefas certas',
  },
]

describe('the number for all of our program', () => {
  for (const { ending, of, tone, en, pt } of endings)
    test(`ends as ${ending} with ${JSON.stringify(of)}`, () => {
      const page = drawn(of)

      expect(readWhole(played(of), '')?.ending).toBe(ending)
      expect(page).toContain(en)
      expect(page).toContain(`class="k-state" data-tone="${tone}"`)
      expect(page).toContain('html-to-markdown')
      expect(drawn(of, '/pt-br')).toContain(pt)
    })

  test('says beside the number how small the jobs are and what the smaller start saves', () => {
    const page = drawn({ kinds: { page: [0.12, 0.07], plain: [0.08, 0.05], all: [0.1, 0.06] } })

    expect(page).toMatch(
      /class="whole-big"><strong>40% cheaper<\/strong>.*<\/div><p>By our estimate, about 3 of the 4 cents saved come from the smaller start, which stays off by default\.</u,
    )
    expect(page).toContain('On short jobs of about 10 cents.')
    expect(page).toContain('<td>12.0</td><td>7.0</td><td>5.0</td>')
    expect(page).toContain('We did not measure the parts apart.')
  })

  test('makes no estimate when the jobs with only the smaller start save nothing', () => {
    const page = drawn({ kinds: { page: [0.12, 0.07], plain: [0.08, 0.08], all: [0.1, 0.06] } })

    expect(page).toContain('On short jobs of about 10 cents.')
    expect(page).not.toContain('estimate')
  })

  test('says beside the number that the smaller start alone has not earned its place', () => {
    const page = beside(['not proven', 34])

    expect(page).toContain('21% cheaper')
    expect(page).toContain('there is no clear difference')
    expect(page).toContain('Right jobs: 34 of 40, against 36 without it.')
    expect(page).toContain('has not earned a place as the default')
    expect(page).toContain('href="/the-start"')
    expect(beside(['not proven', 34], '/pt-br')).toContain('não mereceu virar o padrão')
    expect(beside(['held', 36])).not.toContain('has not earned')
    expect(drawn({})).not.toContain('smaller start alone')
  })

  test('shows the facts first and keeps everything else in one closed part', () => {
    const page = beside(['not proven', 34])
    const [open = '', closed = '', ...more] = page.split('<details')

    expect(more).toEqual([])
    expect(closed).not.toMatch(/^[^>]*\sopen/u)
    expect(open).toContain('Right jobs: 36 of 40, against 36 of 40 without it.')
    expect(open).not.toMatch(/a second time|another session|html-to-markdown|One recording/u)
    for (const said of ['a second time', 'after another session', 'html-to-markdown', 'One recording'])
      expect(closed).toContain(said)
  })

  test('gives the main place to what we recommend and shows the other test beside it', () => {
    const kinds = { page: [0.12, 0.07], plain: [0.08, 0.05], all: [0.1, 0.06] } satisfies Played['kinds']
    const page = shown([
      readWhole(played({ kinds }), '/usual', 'overall-usual-start'),
      readWhole(played({ kinds }), '/all', 'overall'),
    ])
    const [main = '', other = ''] = page.split('class="whole-beside"')

    expect(main).toContain('What we recommend of Setsuzoku')
    expect(main).toContain('no job in it pastes a log')
    expect(main).toContain('href="/usual"')
    expect(main).not.toContain('come from the smaller start')
    expect(other).toContain('With the smaller start as well')
    expect(other).toContain('come from the smaller start')
    expect(other).toContain('href="/all"')
  })

  test('says in plain words where what we recommend saves nothing, and that the log form is not in it', () => {
    const kinds = {
      page: [0.12, 0.09],
      change: [0.0856, 0.0861],
      plain: [0.0762, 0.0764],
      all: [0.1, 0.09],
    } satisfies Played['kinds']
    const main = readWhole(played({ kinds }), '/usual', 'overall-usual-start')
    const page = shown([main])

    expect(main?.gains.map(({ kind }) => kind)).toEqual(['page', 'plain', 'change'])
    expect(page.match(/no gain/gu)?.length).toBeGreaterThanOrEqual(2)
    expect(page).toContain('Read a pasted web page')
    expect(page.split('<details')[0]).toContain('The form for pasted logs is not in this number.')
    expect(page).not.toContain('only the smaller start')
    expect(page).not.toContain('-0.0')
    expect(shown([main], '/pt-br')).toContain('sem ganho')
  })

  test('puts the price soon after another session beside the first one, each with its own name', () => {
    const page = drawn({})

    expect(page).toContain('First session <small>nothing stored yet</small>')
    expect(page).toContain('Soon after another <small>less than an hour later</small>')
    expect(page).toContain('<strong>30% cheaper</strong>')
  })

  test('claims no saving in words where none is proven', () => {
    const page = drawn({ price: ['not proven', -8] })

    expect(page).toContain('<strong>no clear difference</strong>')
    expect(page).not.toContain('heaper')
  })

  test('is not there before the recording is complete', () => {
    expect(readWhole(undefined, '')).toBeUndefined()
    expect(drawn({ provisional: 'first part, 10 of 40' })).toBe('')
  })
})
