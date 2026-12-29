import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { kindsAsked, switchOnOf } from '../../../src/data/short-outputs.server.ts'
import { bareColoursIn } from '../../../src/machine/bare-colours.ts'
import { flavorRows } from '../flavors/rows.ts'
import { FlavorsToday } from '../flavors/today.tsx'
import { digestOf } from '../summary/data.server.ts'
import { AllNumbers } from './all-numbers.tsx'
import { Beside } from './beside.tsx'
import { toolHead, toolNumbers } from './data.server.ts'

/** Whole pages are drawn here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

type Draw = () => ReactNode

function listOf(tool: string): ReactNode {
  const head = toolHead('ai', tool)
  if (!head) throw new Error(`${tool} has no page`)
  return (
    <Beside head={head} section="tests" opened="">
      {null}
    </Beside>
  )
}

function numbersOf(tool: string): ReactNode {
  const [head, measures] = [toolHead('ai', tool), toolNumbers('ai', tool)]
  if (!head || !measures) throw new Error(`${tool} has no numbers`)
  return <AllNumbers head={head} measures={measures} />
}

function flavorsToday(): ReactNode {
  const [digest, switchOn, kinds] = [digestOf('ai', 'flavors'), switchOnOf('flavors'), kindsAsked()]
  if (!digest || !switchOn) throw new Error('flavors has no results')
  return (
    <FlavorsToday
      rows={flavorRows(digest, switchOn, kinds)}
      asked={[...switchOn.tests, kinds.test]}
      refusal={kinds.refusal}
    />
  )
}

/** The markup of a part of the site at an address, which also chooses the language. */
function drawn(at: string, draw: Draw): string {
  const Stub = createRoutesStub([{ path: '*', Component: () => draw() }])
  return renderToStaticMarkup(<Stub initialEntries={[at]} />)
}

/** Each reason, the page that needs it and what it says in both languages. */
const REASONS: [name: string, path: string, draw: Draw, en: RegExp, pt: RegExp][] = [
  [
    'a saving that may bring more mistakes',
    '/ai/flavors/tests',
    () => listOf('flavors'),
    /Saves, but may make more mistakes/g,
    /Economiza, mas pode errar mais/g,
  ],
  [
    'texts that are cut',
    '/ai/flavors',
    flavorsToday,
    /some times, paths and addresses cut in the middle/g,
    /algumas horas, caminhos e endereços cortados no meio/g,
  ],
  [
    'a range that holds both more and less, above the table',
    '/ai/difftastic/numbers',
    () => numbersOf('difftastic'),
    /a typical job: [-−+\d.]+% to [-−+\d.]+%/g,
    /tarefa típica: [-−+\d,]+% a [-−+\d,]+%/g,
  ],
  [
    'a number that was only counted, above the table',
    '/ai/difftastic/numbers',
    () => numbersOf('difftastic'),
    /only counted, chance not checked/g,
    /só contado, sem checar o acaso/g,
  ],
  [
    'a gain beside worse work, above the table',
    '/ai/difftastic/numbers',
    () => numbersOf('difftastic'),
    /a gain counts for nothing yet/g,
    /um ganho ainda não conta/g,
  ],
  [
    'too few tests, above the table',
    '/ai/ai-memory/numbers',
    () => numbersOf('ai-memory'),
    /too few tests for a range/g,
    /poucos testes para uma faixa/g,
  ],
]

describe('a yellow number of a published page', () => {
  for (const [name, path, draw, en, pt] of REASONS)
    test(`has no other reason than this one: ${name}`, async () => {
      const said = [
        { html: drawn(path, draw), reason: en },
        { html: drawn(`/pt-br${path}`, draw), reason: pt },
      ]
      const found = await Promise.all(
        said.map(async ({ html, reason }) => ({
          stands: html.search(reason) >= 0,
          bare: (await bareColoursIn(html)).length,
          bareWithout: (await bareColoursIn(html.replaceAll(reason, ''))).length > 0,
        })),
      )
      expect(found).toEqual([
        { stands: true, bare: 0, bareWithout: true },
        { stands: true, bare: 0, bareWithout: true },
      ])
    })

  test('needs the tie between the table and the words above it', async () => {
    const html = drawn('/ai/ai-memory/numbers', () => numbersOf('ai-memory'))
    expect(await bareColoursIn(html.replaceAll(/ aria-describedby="[^"]+"/g, ''))).not.toEqual([])
  })
})
