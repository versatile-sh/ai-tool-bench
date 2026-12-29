import { describe, expect, test } from 'bun:test'
import { select } from '../select/data.server.ts'
import { share } from '../score/words.ts'
import { callOfTool } from '../select/tool-call.server.ts'
import { PASTED } from '../select/words.ts'
import { homeData } from '../home/data.server.ts'
import { PROGRAM_ID } from '../../../src/data/program.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import { suites } from '../../../src/suites.ts'
import type { Answer, Filled } from '../../../src/data/scorecard.ts'
import type { Toned } from '../../../src/data/tone.ts'
import type { CallRow } from '../select/data.server.ts'
import { endsOf, placed } from './board.tsx'
import { commandsOf, completeTools, landingData, onRuler, pastedOf, stillInTest } from './data.server.ts'
import { judged, noteOf, summaryOf } from './words.ts'

const row = (id: Filled['id'], without: number, own: number, proven = true): Filled => ({
  id,
  sides: [{ value: without }, { value: own }],
  mark: own < without ? 'better' : 'worse',
  proven,
})

const unproven = (change: number, more: Partial<Answer> = {}): Answer => ({
  main: 'price',
  change,
  proven: false,
  failed: false,
  lost: false,
  ...more,
})

describe('the small line under a headline', () => {
  test('names the number of a whole recording that proves nothing, and says that it may be chance', () => {
    expect(noteOf('en', unproven(17.6), 'facts')).toBe(
      'No clear difference: 18% more expensive, may be chance.',
    )
    expect(noteOf('pt-br', unproven(17.6), 'dados')).toBe(
      'Sem diferença clara: 18% mais caro, pode ser acaso.',
    )
  })

  test('names no number where nearly nothing moved or the recording goes on', () => {
    const early = { pairs: 40, of: 130 }
    expect(noteOf('en', unproven(0.4), 'facts')).not.toContain('%')
    expect(noteOf('en', unproven(-12, { early }), 'facts')).not.toContain('%')
  })
})

describe('a tool that is there to remember', () => {
  test('says first whether it remembers better, with the numbers of its result, and the price after it', () => {
    const passed = caseOf(suites[0]!, 'memory-said', 'ai-memory')?.standings.map(
      ({ arm, quality }) => [arm, quality['change passes the check']] as const,
    )
    const of = (arm: string) => passed?.find(([own]) => own === arm)?.[1]
    expect([of('ai-memory'), of('own-memory')]).toMatchObject([
      { passed: 20, total: 20 },
      { passed: 15, total: 20 },
    ])
    expect(noteOf('en', unproven(1.9), 'jobs', 'ai-memory')).toBe(
      'It got 20 of 20 right, the memory of Claude Code 15 of 20. Price: 1.9% more expensive, may be chance.',
    )
  })
})

describe('one measure', () => {
  test('is green where it is a proven gain, and has no colour where the work of that side got worse', () => {
    expect(judged('en', row('price', 0.2, 0.1))).toMatchObject({ tone: 'good', verdict: 'better' })
    expect(judged('en', { ...row('price', 0.2, 0.1), doubt: true })).toEqual({
      difference: '50% cheaper',
      verdict: 'better',
    })
  })

  test('celebrates nothing where the difference is tiny or both numbers read alike', () => {
    for (const tiny of [row('total', 3785, 3778), row('total', 3840, 3796), row('reasoned', 1000, 991)])
      expect(judged('en', tiny)).toEqual({ difference: 'same', tone: 'even' })
  })

  test('calls a small difference that may be chance the same, and a proven one by its number', () => {
    expect(judged('en', row('reasoned', 164.1, 165.9, false))).toEqual({ difference: 'same', tone: 'even' })
    expect(judged('pt-br', row('reasoned', 100.4, 150.3))).toMatchObject({ difference: '50 a mais' })
  })

  test('never says that nothing is more or less', () => {
    expect(judged('en', row('toolCalls', 0.01, 0.05))).toEqual({ difference: 'same', tone: 'even' })
  })

  test('is yellow while it may be chance', () => {
    expect(judged('pt-br', row('price', 0.2, 0.1, false))).toMatchObject({
      tone: 'even',
      verdict: 'não é claro',
    })
  })
})

const times = (count: number, tone: Toned): Toned[] => Array.from({ length: count }, () => tone)

const of = (clean: number, caught: number, all = 12): string =>
  summaryOf('en', [
    ...times(clean, { tone: 'good', catch: false }),
    ...times(caught, { tone: 'good', catch: true }),
    ...times(all - clean - caught, { tone: 'even', catch: false }),
  ])

describe('the sentence about the whole benchmark', () => {
  test('counts every green tool and says which of them have a catch', () => {
    expect(of(0, 0)).toBe('So far, none saves money.')
    expect(of(0, 1)).toBe('So far, one of 12 saves money, with a catch.')
    expect(of(0, 3)).toBe('So far, 3 of 12 save money, each with a catch.')
    expect(of(1, 3)).toBe('So far, 4 of 12 save money, one of them without a catch.')
    expect(of(5, 0)).toBe('So far, 5 of 12 save money.')
    expect(of(12, 0)).toBe('So far, all 12 save money.')
  })

  test('counts apart the tools that save only with a pasted text that loses something', () => {
    const even = { tone: 'even' as const, catch: false }
    const all = [
      { tone: 'good' as const, catch: false },
      { ...even, once: true },
      { ...even, once: true },
      even,
    ]
    expect(summaryOf('en', all)).toBe(
      'So far, one of 4 saves money. 2 more do so only with pasted text, which loses something.',
    )
    expect(summaryOf('pt-br', all)).toBe(
      'Por enquanto, uma de 4 economiza. Mais 2 só economizam com texto colado, que perde algo.',
    )
  })
})

const evenly = (count: number) => Array.from({ length: count }, (_, index) => ({ x: index * 8, width: 125 }))

describe('the ruler', () => {
  test('always reaches half as much again on both sides of zero', () => {
    expect(endsOf([])).toEqual([-50, 50])
    expect(endsOf([-45, 99])).toEqual([-60, 110])
  })

  test.each([1, 5, 12])('keeps %d labels on one side apart, wherever their points are', (count) => {
    const points = Array.from({ length: count }, () => ({ x: 50, width: 125 }))
    const spots = placed(points, 720)
    for (const side of ['top', 'bottom']) {
      const centres = spots.filter((spot) => spot.side === side).map(({ label }) => (label / 100) * 720)
      for (const [index, centre] of centres.slice(1).entries())
        expect(centre - (centres[index] ?? 0)).toBeGreaterThanOrEqual(125)
    }
  })

  test('fits twelve tools with their longest words on two sides, none over another', () => {
    const widths = [164, 122, 122, 148, 148, 122, 134, 134, 142, 142, 122, 148]
    const spots = placed(widths.map((width, index) => ({ x: 40 + index, width })))
    for (const [index, spot] of spots.entries())
      for (const [other, next] of spots.entries())
        if (other > index && next.side === spot.side)
          expect(((next.label - spot.label) / 100) * 832).toBeGreaterThanOrEqual(
            ((widths[index] ?? 0) + (widths[other] ?? 0)) / 2,
          )
  })

  test('uses the second side only when one is full, so that no line crosses a label', () => {
    expect(new Set(placed(evenly(5), 720).map(({ side }) => side))).toEqual(new Set(['top']))
    expect(placed(evenly(12), 720).map(({ side }) => side)).toEqual(
      Array.from({ length: 12 }, (_, index) => (index % 2 === 1 ? 'bottom' : 'top')),
    )
  })

  test('lets only the name and its badges answer to the mouse, never the line below them', async () => {
    const css = await Bun.file(new URL('../../styles/landing.css', import.meta.url)).text()
    const flat = css.slice(css.indexOf('.lp-pins li[data-side]'))
    expect(flat).toMatch(/\.lp-pins a \{[^}]*pointer-events: none/)
    expect(flat).toMatch(/\.lp-tag \{[^}]*pointer-events: auto/)
    expect(css).not.toContain('clip-path: var(')
  })

  test('holds only the price of whole jobs; a tool with another measure waits below', () => {
    const tools = [
      { tool: 'yek', answer: { main: 'price' as const } },
      { tool: 'ast-grep', answer: { main: 'read' as const } },
    ]
    expect(onRuler(tools)).toEqual({ priced: tools.slice(0, 1), unpriced: ['ast-grep'] })
  })
})

const call = (typed: string | undefined, standing: CallRow['standing']): CallRow => ({
  id: `${typed} ${standing}`,
  name: { en: `x for ${typed}`, 'pt-br': `x em ${typed}` },
  typed: typed === undefined ? undefined : { en: typed, 'pt-br': typed },
  to: { en: 'x', 'pt-br': 'x' },
  standing,
  reason: '',
  no: { en: '', 'pt-br': '' },
  said: { en: '', 'pt-br': '' },
  why: { en: '', 'pt-br': '' },
  toned: { tone: 'none', catch: false },
  passed: 0,
  change: 0,
})

describe('the commands of our own tool', () => {
  test('are each shown once, with the way that came furthest, and none that is off', () => {
    const rows = [
      call('wc -l', 'on'),
      call(undefined, 'waits'),
      call('wc -l', 'waits'),
      call('find', 'waits'),
      call('find', 'off'),
      call('diff', 'off'),
    ]
    expect(commandsOf(rows).map(({ typed, standing }) => [typed.en, standing])).toEqual([
      ['wc -l', 'on'],
      ['find', 'waits'],
    ])
  })

  test('stand beside the counts of every call, as on its own page', () => {
    expect(landingData().ours?.counts).toEqual(select()?.counts)
  }, 240_000)
})

describe('the tools that wait for a result', () => {
  test('never hold one whose recording is complete and priced, and the ruler holds only prices', () => {
    expect(stillInTest(['a', 'b'], new Set(['b']))).toEqual(['a'])
    const complete = completeTools()
    const { tools, waiting } = landingData()
    const shown = new Set([
      ...tools.map(({ tool }) => tool),
      ...onRuler(homeData().tools).unpriced,
      'vxc',
      'small-start',
      PROGRAM_ID,
    ])
    expect([...complete].filter((tool) => !shown.has(tool))).toEqual([])
    expect(waiting.filter((tool) => complete.has(tool) && tools.some((one) => one.tool === tool))).toEqual([])
    for (const { answer } of tools) expect(answer.main).toBe('price')
  }, 240_000)
})

describe('the texts that a person pastes', () => {
  test('show one line for a kind, a way that is on before one that asks', () => {
    const [page = '', data = ''] = Object.keys(PASTED)
    const lines = pastedOf([
      { job: page, standing: 'asks', change: -42 },
      { job: page, standing: 'asks', change: -45 },
      { job: data, standing: 'asks', change: -90 },
      { job: data, standing: 'on', change: -7 },
    ])
    expect(lines.map(({ id, standing, change }) => [id, standing, change])).toEqual([
      [page, 'asks', -45],
      [data, 'on', -7],
    ])
  })

  test('have a name for every kind that the table holds', () => {
    const named = (select()?.pasted ?? []).filter(({ job, standing }) => job || standing !== 'off')
    expect(named.filter(({ job = '' }) => !PASTED[job])).toEqual([])
  })
})

describe('a tool that stood beside the main one in a test', () => {
  const known = new Set(landingData().tools.map(({ tool }) => tool))

  test('is on the first page as soon as the test has its result', () => {
    for (const suite of suites)
      for (const [id, guests] of Object.entries(suite.guests))
        for (const guest of guests)
          if (caseOf(suite, id, guest)?.items.length) expect([guest, known.has(guest)]).toEqual([guest, true])
  })

  test.each(['serena', 'tokensave'])('is said to cost more only while that is proven: %s', (guest) => {
    const answer = landingData().tools.find(({ tool }) => tool === guest)?.answer
    if (!answer) return
    expect(callOfTool(guest)?.why?.en).toBe(`Whole jobs cost ${share('en', answer.change)} more with it.`)
    expect([answer.proven, answer.change > 0]).toEqual([true, true])
  })
})
