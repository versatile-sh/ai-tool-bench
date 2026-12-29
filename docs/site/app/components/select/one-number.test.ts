import { expect, setDefaultTimeout, test } from 'bun:test'
import { homeData } from '../home/data.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { headlineOf, share } from '../score/words.ts'
import { shortName } from '../tool/short-names.ts'
import { leanOf } from '../../../src/data/situation.ts'
import { select } from './data.server.ts'
import { verdicts } from './verdicts.server.ts'

setDefaultTimeout(300_000)

const tools = homeData().tools.filter(({ answer }) => answer.main === 'price')
const { on = [], asks = [], never = [] } = verdicts() ?? {}

test('a tool that costs more has the number of the home page on our own page, and its row names the test', () => {
  const rows = never.filter(({ badge }) => badge.en.endsWith('more expensive'))
  expect(rows.length).toBeGreaterThan(0)
  const said = rows.map(({ tool, badge, at, test: from }) => ({
    tool,
    badge: badge.en,
    at,
    href: from?.href,
  }))
  const wanted = rows.map(({ tool, test: from }) => {
    const front = tools.find((one) => one.tool === tool)
    return {
      tool,
      badge: `${share('en', front?.answer.change ?? 0)} more expensive`,
      at: from && front && shortName({ id: front.test, name: from.name }),
      href: from?.href.replace(/[^/]+$/u, front?.test ?? ''),
    }
  })
  expect(said).toEqual(wanted)
})

test('a price from the same test is the same number on both pages', () => {
  const other = [...on, ...asks].flatMap(({ tool, badge, test: from }) => {
    const front = tools.find((one) => one.tool === tool && from?.href.endsWith(`/${one.test}`))
    const same =
      !front || !badge.en.endsWith('cheaper') || badge.en === `${share('en', front.answer.change)} cheaper`
    return same ? [] : [`${tool}: ${badge.en}, ${share('en', front.answer.change)} on the home page`]
  })
  expect(other).toEqual([])
})

test('proven ways for the same pasted text show one test, the better one first', () => {
  const rows = (select()?.pasted ?? []).filter(({ standing }) => standing === 'on')
  const jobs = new Set(rows.map(({ job }) => job))
  for (const job of jobs) {
    const own = rows.filter((one) => one.job === job)
    if (!own.some(({ second }) => second)) continue
    expect(new Set(own.map(({ test: from }) => from?.href)).size).toBe(1)
    expect(own.map(({ change }) => change)).toEqual(own.map(({ change }) => change).toSorted((a, b) => a - b))
    expect(own[0]?.second).toBeFalsy()
  }
  expect(rows.some(({ second }) => second)).toBe(true)
})

test('a question is called probably cheaper or dearer only where its own test leans that way', () => {
  const said = never.flatMap(({ tone, badge, test: from, tool }) => {
    const answer = tool && briefScoreOf(from?.href.split('/').at(-1) ?? '', tool)?.answer
    if (tone !== 'even' || !answer) return []
    const label = headlineOf(answer).en.toLowerCase()
    return [[badge.en.startsWith('probably') ? badge.en : '', leanOf(answer) ? label : '']]
  })
  expect(said.length).toBeGreaterThan(0)
  expect(said.map(([badge]) => badge)).toEqual(said.map(([, label]) => label))
})
