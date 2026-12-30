import { expect, setDefaultTimeout, test } from 'bun:test'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { bareColoursIn } from '../../../src/machine/bare-colours.ts'
import type { Filled } from '../../../src/data/scorecard.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { toolName } from '../../figures/tools.tsx'
import { valueOf } from '../score/words.ts'
import { Board } from './board.tsx'
import { landingData, type Tool } from './data.server.ts'
import { usePick } from './use-pick.ts'
import { reasonOf } from './reading.tsx'
import { Seen } from './seen.tsx'
import { figureOf, hasVerdict } from './words.ts'

/** The whole first page is read here, also while other work keeps the computer busy. */
setDefaultTimeout(240_000)

const { tools, waiting } = landingData()
const ranked = tools.filter(({ tone }) => hasVerdict(tone))

const Drawn = () => <Board tools={tools} waiting={waiting} pick={usePick()} />

function rowsAt(address: string): string[] {
  const Stub = createRoutesStub([{ path: '*', Component: Drawn }])
  const html = renderToStaticMarkup(<Stub initialEntries={[address]} />)
  const list = html.split('class="lp-rows"')[1]?.split('</ul>')[0] ?? ''
  return list.split('<li>').slice(1)
}

const ownOf = (language: LanguageId, rows: Filled[], id: Filled['id']): string => {
  const row = rows.find((one) => one.id === id)
  if (!row) throw new Error(`the test has no ${id}`)
  return valueOf(language, id, row.sides[1])
}

const wordsOf = (language: LanguageId, { tool, answer, rows }: Tool): string[] => [
  toolName(tool),
  figureOf(language, answer),
  ownOf(language, rows, 'price'),
  `${ownOf(language, rows, 'right')} ${language === 'en' ? 'right' : 'certas'}`,
]

test.each([
  ['en', '/'],
  ['pt-br', '/pt-br'],
] as const)('the row of a tool holds its name, figure, price and right answers: %s', (language, address) => {
  const drawn = rowsAt(address)
  const byPrice = ranked.toSorted((a, b) => a.answer.change - b.answer.change)
  expect(drawn.length).toBeGreaterThan(0)
  expect(drawn).toHaveLength(ranked.length)
  for (const [at, one] of byPrice.entries()) {
    const label = /aria-label="([^"]*)"/.exec(drawn[at] ?? '')?.[1] ?? ''
    const seen = (drawn[at] ?? '').replaceAll(/<[^>]*>/g, ' ')
    const missing = wordsOf(language, one).filter((word) => !seen.includes(word) || !label.includes(word))
    expect([one.tool, missing]).toEqual([one.tool, []])
  }
})

/** What the panel says about a tool that a reader has chosen, without the parts that only the eye gets. */
function panelOf(address: string, tool: Tool): string {
  const Stub = createRoutesStub([{ path: '*', Component: () => <Seen of={tool} picked /> }])
  return renderToStaticMarkup(<Stub initialEntries={[address]} />)
}

test('the panel of a tool that saves only with a pasted file says so, as the list does', () => {
  const pasted = tools.flatMap((one) => (one.once ? [{ one, once: one.once }] : []))
  expect(pasted.length).toBeGreaterThan(0)
  for (const { one, once } of pasted)
    expect(panelOf('/', one)).toContain(
      `<em>${figureOf('en', { main: 'price', change: once.change })} only when pasted, and loses something</em>`,
    )
})

test('the key of the panel names a gain that does not count yet, and grey, only where a card shows them', () => {
  const shown = tools.flatMap(({ five }, at) => (five ? [{ five, html: panelOf('/', tools[at]!) }] : []))
  for (const { five, html } of shown) {
    expect(html.includes('may be luck, or does not count yet')).toBe(
      five.cells.some(({ state }) => state === 'doubt'),
    )
    expect(html.includes('data-is="held"')).toBe(five.cells.some(({ state }) => state === 'held'))
  }
})

test.each([
  ['en', '/'],
  ['pt-br', '/pt-br'],
] as const)('the panel of a tool says why its price has that colour: %s', async (language, address) => {
  const reasons = ranked.map((one) => ({ one, why: reasonOf(language, one) }))
  expect(reasons.some(({ why }) => why)).toBe(true)
  for (const { one, why } of reasons)
    expect([one.tool, panelOf(address, one).includes(`<em>${why}</em>`)]).toEqual([one.tool, Boolean(why)])
  const bare = await Promise.all(ranked.map((one) => bareColoursIn(panelOf(address, one))))
  expect(bare.flat()).toEqual([])
})
