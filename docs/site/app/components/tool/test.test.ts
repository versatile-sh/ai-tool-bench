import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { idleWords } from '../score/answer.tsx'
import { leanOf } from '../../../src/data/situation.ts'
import { suites } from '../../../src/suites.ts'
import { toolHead, toolTest, type OpenedTest, type TestRow } from './data.server.ts'
import { TestPanel } from './test.tsx'

/** Every test of every tool is drawn here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const opened = suites.flatMap((suite) =>
  Object.keys(suite.tools).flatMap((tool) =>
    (toolHead(suite.id, tool)?.tests ?? []).flatMap((row) => {
      const found = toolTest(suite.id, tool, row.id)
      return found ? [{ test: found, row }] : []
    }),
  ),
)

const drawn = ({ test: shown, row }: { test: OpenedTest; row: TestRow }): string => {
  const Stub = createRoutesStub([
    { path: '/', Component: () => createElement(TestPanel, { test: shown, row }) },
  ])
  return renderToStaticMarkup(createElement(Stub))
}

const ENTITIES: Record<string, string> = {
  '&amp;': '&',
  '&lt;': '<',
  '&gt;': '>',
  '&quot;': '"',
  '&#x27;': "'",
}

const textOf = (markup: string): string =>
  markup
    .replace(/<[^>]*>/g, '')
    .replace(/&(?:amp|lt|gt|quot|#x27);/g, (entity) => ENTITIES[entity]!)
    .replace(/\s+/g, ' ')

const flat = (text: string): string => text.replace(/\s+/g, ' ').trim()

/** What limits a result and how the test was set up, which the page holds also while its panels are closed. */
const behind = ({ test: { brief, meta, score } }: { test: OpenedTest }): string[] =>
  [
    brief.question.en,
    brief.how.en,
    brief.open.en,
    ...meta.status.reasons.map((reason) => reason.en),
    score?.answer?.because?.en,
    score?.answer?.leftOut?.en,
    score?.idle && idleWords('en', score.idle),
    meta.notes.reference?.en,
    meta.notes.idle?.en,
  ].flatMap((text) => (text ? [flat(text)] : []))

describe('an opened test', () => {
  const pages = opened.map((one) => Object.assign({ markup: drawn(one) }, one))

  test('says in one headline what comes out', () => {
    expect(pages.length).toBeGreaterThan(0)
    const wrong = pages.filter(({ markup }) => (markup.match(/class="s-big"/g)?.length ?? 0) !== 1)

    expect(wrong.map(({ row }) => row.id)).toEqual([])
  })

  test('repeats no label as a wall, closed panels too: a table says once why its numbers prove nothing', () => {
    const labels =
      /no clear difference|not clear|only counted|may be chance|too few tests|too few examples|not tested yet|no range/gi
    const walls = pages.flatMap(({ markup, row }) => {
      const found = textOf(markup)
        .toLowerCase()
        .match(labels)
        ?.reduce<Map<string, number>>((all, one) => all.set(one, (all.get(one) ?? 0) + 1), new Map())
      return [...(found ?? [])]
        .filter(([, times]) => times > 5)
        .map(([label, times]) => `${row.id}: ${label} ${times}`)
    })
    expect(walls).toEqual([])
  })

  test('never says that the price has no clear side where the headline says that it leans', () => {
    const leaning = pages.filter(({ test: { score } }) => score?.answer && leanOf(score.answer))
    expect(leaning.length).toBeGreaterThan(0)
    for (const { row, markup } of leaning) {
      const text = textOf(markup)
      expect([row.id, text]).toEqual([row.id, expect.stringMatching(/Probably (?:saves|costs more)/)])
      expect([row.id, text]).toEqual([
        row.id,
        expect.not.stringMatching(/No clear difference: price|that is chance/),
      ])
    }
  })

  test('explains every mark beside a number that proves nothing', () => {
    const marked = pages.filter(({ markup }) => /\d[^<]*(?:<!-- -->)? \*</.test(markup))
    expect(marked.length).toBeGreaterThan(0)
    for (const { markup } of marked) expect(textOf(markup)).toMatch(/\* No (?:range|side is)/)
  })

  test('holds every limit of the result and the setup in the text of the page, closed panels too', () => {
    const missing = pages.flatMap((one) => {
      const text = textOf(one.markup)
      return behind(one)
        .filter((said) => !text.includes(said))
        .map((said) => `${one.row.id}: ${said}`)
    })

    expect(missing).toEqual([])
  })

  test('names a job by its library first, and no two rows of one list alike', () => {
    const lists = pages.flatMap(({ row, markup }) =>
      markup
        .split('class="jb-list k-card"')
        .slice(1)
        .map((list) => ({
          id: row.id,
          names: [...list.matchAll(/<b class="jb-what"[^>]*>(.*?)<\/b>/g)].map((found) => textOf(found[1]!)),
        })),
    )
    const asked = lists.flatMap(({ names }) => names.filter((name) => name.includes(' · ')))
    const alike = lists.flatMap(({ id, names }) =>
      names.filter((name, at) => names.indexOf(name) !== at).map((name) => `${id}: ${name}`),
    )

    expect(asked.length).toBeGreaterThan(0)
    expect(asked.filter((name) => !/^\S+ · (build|fix|understand)$/.test(name))).toEqual([])
    expect(alike).toEqual([])
  })

  test('opens none of its three panels by itself and links its raw data', () => {
    const ids = (found: typeof pages) => found.map(({ row }) => row.id)

    expect(ids(pages.filter(({ markup }) => /name="test-more"[^>]* open=""/.test(markup)))).toEqual([])
    expect(
      ids(pages.filter(({ test: shown, markup }) => !markup.includes(shown.meta.files.result.url))),
    ).toEqual([])
  })
})
