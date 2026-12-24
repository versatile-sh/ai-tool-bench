import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { evalList, evalOf } from '../data/evals.server.ts'
import { IDLE } from '../data/notes.ts'
import { caseOf } from '../data/store.server.ts'
import { languages, localize } from '../languages.ts'
import { suiteById, suites } from '../suites.ts'
import { fileAt } from './files.server.ts'
import { testLines } from './index.server.ts'
import { invented } from './invented.ts'
import { isAbsent } from './say.ts'
import { tenth } from './sums.ts'
import { testFile } from './test.server.ts'
import { toolFile } from './tool.server.ts'
import { trial } from './trial.ts'

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const tests = evalList().map(({ id, tool, suite }) => ({ id, tool, suite }))
const files = new Map(tests.map(({ id, tool }) => [`${tool}/${id}`, testFile(tool, id)]))
const lines = testLines()

const waysOf = (tool: string, id: string) => {
  const found = files.get(`${tool}/${id}`)?.simpler_ways
  return found === undefined || isAbsent(found) ? [] : found
}

const ways = tests.flatMap(({ id, tool, suite }) =>
  waysOf(tool, id).map((way) => ({ id, tool, suite, side: way.side, way })),
)

const inMap = new Set(suites.flatMap(({ categories }) => categories.flatMap(({ tools }) => tools)))

/** The check of our own measuring is no tool, so the map leaves it out. */
const listed = ways.filter(({ tool }) => inMap.has(tool))

describe('a simpler way without the tool', () => {
  test.each(tests)('$tool $id tells every one of the test', ({ id, tool }) => {
    const simple = files
      .get(`${tool}/${id}`)
      ?.sides.filter(({ id: side, role }) => role === 'simple-way' && !IDLE.test(side))
    expect(waysOf(tool, id).map(({ side }) => side)).toEqual(simple?.map(({ id: side }) => side) ?? [])
  })

  test.each(tests)('$tool $id says the same in the test, in the tool and in the index', ({ id, tool }) => {
    const said = files.get(`${tool}/${id}`)?.simpler_ways
    expect(said).toBeDefined()
    expect(lines.find((line) => line.id === id && line.tool === tool)?.simpler_ways).toEqual(said)
    expect(toolFile(tool)?.tests.find((line) => line.id === id)?.simpler_ways).toEqual(said)
  })

  test.each(ways)('$tool $side adds up the raw result', ({ id, tool, suite, side, way }) => {
    const { items } = caseOf(suiteById(suite)!, id, tool)!
    const base = evalOf(id, tool)?.sides.find(({ role }) => role === 'baseline')?.arm ?? ''
    const sum = (arm: string): number =>
      items.reduce((total, { metrics }) => total + (metrics[way.measure]?.[arm] ?? 0), 0)
    const wanted = items.reduce((total, { facts }) => total + (facts?.wanted ?? 0), 0)
    const kept = items.reduce((total, { facts }) => total + (facts?.arms[side] ?? 0), 0)
    expect(way.change_pct).toBe(tenth(100 * (sum(side) / sum(base) - 1)))
    if (wanted > 0) expect(way.facts).toMatchObject({ kept, of: wanted })
    expect(way.examples_less + way.examples_same + way.examples_more).toBe(items.length)
  })

  test('stands in both maps with its sentence and its command', () => {
    for (const { id: language } of languages) {
      const map = fileAt(localize(language, '/llms.txt'))?.body ?? ''
      for (const { way } of listed) {
        expect(map).toContain(`“${way.name[language]}”: ${way.sentence[language]}`)
        if (way.command) expect(map).toContain(way.command)
      }
    }
  })
})

describe('a simpler way in an invented test', () => {
  const { begin, end } = trial(
    invented({
      id: 'toon-json',
      wanted: [30, 30],
      sides: [
        { name: 'raw', role: 'baseline', values: [1000, 1000] },
        { name: 'jq-compact', role: 'control', values: [845, 845], command: 'jq -c . data.json' },
        { name: 'toon', role: 'candidate', values: [830, 830] },
      ],
    }),
  )
  beforeAll(begin)
  afterAll(end)

  test('is said with what it saves, in how many examples, what it keeps and what to type', () => {
    expect(testFile('toon', 'toon-json')?.simpler_ways).toMatchObject([
      { side: 'jq-compact', change_pct: -15.5, facts: { kept: 60, of: 60 } },
    ])
    expect(fileAt('/llms.txt')?.body).toMatch(
      /Simpler way, “Removes JSON spacing”: 16% less to read.+ Shorter in 2 of 2 examples, 60 of 60 .+ kept\. `jq -c \. data\.json`/,
    )
  })
})
