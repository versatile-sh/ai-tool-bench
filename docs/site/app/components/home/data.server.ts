import { recordedOf } from '../../../src/data/recorded.ts'
import { caseOf, dataVersion } from '../../../src/data/store.server.ts'
import type { Answer, MeasureId, Scorecard } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { suites } from '../../../src/suites.ts'
import type { Tone } from '../../kit/state.tsx'
import { lensExample } from '../lens/data.server.ts'
import { people } from '../people/data.server.ts'
import { entries, waiting } from '../results/list.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { COLOURS, headlineOf, stateOf, toneOf } from '../score/words.ts'
import { select } from '../select/data.server.ts'
import { races } from '../vxc/data.server.ts'

/** What the most telling test of one tool says, as the rest of the site says it. */
export type Reading = {
  tool: string
  tone: Tone
  /** The colour of the main number itself: proven better or worse, else that of the verdict. */
  figure: Tone
  word: Words
  answer: Answer
  /** The score of the test, with the two measures that the home draws. */
  card: Scorecard
  measures: MeasureId[]
  /** What the test looks for, in the plural. */
  kept: Words
  what: Words
  href: string
  /** The test that the numbers come from. */
  test: string
}

const DRAWN: Record<'model' | 'text', MeasureId[]> = {
  model: ['price', 'right'],
  text: ['read', 'factsRead'],
}

function testedOf(): Reading[] {
  return entries()
    .flatMap((entry): Reading[] => {
      if (entry.kind === 'people' || entry.unused) return []
      const score = briefScoreOf(entry.test, entry.tool)
      const answer = score?.answer
      if (!answer || !score.task) return []
      const measures = DRAWN[score.card.model ? 'model' : 'text']
      const moved = toneOf(answer)
      return [
        {
          tool: entry.tool,
          test: entry.test,
          tone: stateOf(answer),
          figure: moved ? COLOURS[moved] : stateOf(answer),
          word: headlineOf(answer),
          answer,
          card: {
            model: score.card.model,
            beside: [],
            rows: score.card.rows.filter((row) => measures.includes(row.id)),
          },
          measures,
          kept: score.task.kept,
          what: entry.what,
          href: entry.href,
        },
      ]
    })
    .toSorted((a, b) => a.answer.change - b.answer.change)
}

/** How many tools stand under each verdict; `awaited` counts the ones with no result yet. */
export function countsOf(tested: Reading[], awaited: number): Record<Tone, number> {
  const counts: Record<Tone, number> = {
    good: 0,
    even: 0,
    bad: 0,
    mid: 0,
    same: 0,
    unknown: 0,
    none: awaited,
  }
  for (const { tone } of tested) counts[tone] += 1
  return counts
}

const EXAMPLE = { test: 'rtk-test-output', tool: 'rtk' }

function collect() {
  const [suite] = suites
  if (!suite) throw new Error('no suite to show')
  const tested = testedOf()
  const awaited = waiting().map(({ tool }) => tool)
  const example = lensExample(EXAMPLE)
  const vxc = races()[0]
  const ours = select()
  return {
    tools: tested,
    waiting: awaited,
    counts: countsOf(tested, awaited.length),
    claude: recordedOf([...tested.map(({ tool }) => tool), ...awaited]),
    examples: tested.reduce((sum, { test, tool }) => sum + (caseOf(suite, test, tool)?.items.length ?? 0), 0),
    example,
    doors: {
      people: people().map((person) => ({
        id: person.id,
        name: person.short,
        skills: person.skills.length,
      })),
      vxc: vxc?.time.values,
    },
    ours: ours && { counts: ours.counts, near: ours.near, tools: ours.tools },
    repository: suite.repository,
  }
}

export type HomeData = ReturnType<typeof collect>

let known: { version: string; data: HomeData } | undefined

/** Everything the home shows, read from the result files and kept until one of them changes. */
export function homeData(): HomeData {
  const version = dataVersion()
  if (known?.version !== version) known = { version, data: collect() }
  return known.data
}
