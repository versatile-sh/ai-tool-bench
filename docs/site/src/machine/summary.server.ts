import type { Brief } from '../../app/components/score/data.server.ts'
import { differenceOf, judgementOf, NAMES, valueOf } from '../../app/components/score/words.ts'
import type { Eval } from '../data/evals.server.ts'
import { isFilled, type Filled, type MeasureId, type Stages, type Taken } from '../data/scorecard.ts'
import type { Reader } from './reader.ts'
import { absent, both } from './say.ts'

/** The measures of a job that an AI does, by the names that the files give them. */
export const MEASURE_NAMES: Record<MeasureId, string> = {
  right: 'right_answers',
  factsRead: 'facts_in_text',
  factsAnswer: 'facts_in_answer',
  wait: 'wait_for_claude',
  total: 'total_time',
  reasoned: 'reasoning_tokens',
  thinkingCalls: 'requests_with_reasoning',
  requests: 'requests_to_the_ai',
  toolCalls: 'tool_uses',
  read: 'text_to_read',
  written: 'text_written',
  price: 'price',
}

const UNITS: Record<MeasureId, string> = {
  right: 'tries',
  factsRead: 'facts',
  factsAnswer: 'facts',
  wait: 'ms',
  total: 'ms',
  reasoned: 'tokens',
  thinkingCalls: 'requests',
  requests: 'requests',
  toolCalls: 'uses',
  read: 'tokens',
  written: 'tokens',
  price: 'dollars',
}

const CHECKED = new Set<MeasureId>(['right', 'factsRead', 'factsAnswer'])

/** The AI that worked in a test; none in a test that compares texts or programs. */
export const modelOf = ({ model }: Eval): string | undefined =>
  model && model !== 'none' ? model : undefined

export const NO_AI = absent('No AI model ran in this test.', 'Nenhum modelo de IA rodou neste teste.')
const NO_TABLE = absent(
  'The page of this test has no table of measures. `results` holds its numbers.',
  'A página deste teste não tem tabela de medidas. `results` tem os números.',
)
const NO_PARTS = absent(
  'The result does not say where the time of a job went.',
  'O resultado não diz para onde foi o tempo de uma tarefa.',
)

const seven = (value: number): number => Number(value.toPrecision(7))

/** One side of a measure; the part of it that its page says below the number has a name of its own. */
const sideOf = (id: MeasureId, { value, of, part }: Taken) =>
  Object.assign(
    { value: seven(value) },
    of !== undefined && { of: seven(of) },
    part !== undefined &&
      (id === 'read' ? { from_the_cache_pct: seven(part) } : { wrong_statements: seven(part) }),
  )

const judged = ({ mark, proven, unasked }: Filled): string =>
  mark === 'same' ? 'same' : proven ? mark : unasked ? 'no-verdict' : 'may-be-chance'

/** The table of measures on the page of a test: both sides, how far apart they are and which one is better. */
export function summaryOf({ card }: Brief) {
  const rows = card.rows.filter(isFilled).map((row) => {
    const { id, sides } = row
    const share = CHECKED.has(id) && sides[0].of === undefined
    return {
      measure: MEASURE_NAMES[id],
      name: NAMES[id],
      unit: share ? 'per cent' : UNITS[id],
      without: sideOf(id, sides[0]),
      with: sideOf(id, sides[1]),
      difference: both((language) => differenceOf(language, row)),
      judged: judged(row),
    }
  })
  return rows.length > 0 ? rows : NO_TABLE
}

const partsOf = ({ waiting, working, tools, rest, reasoning }: Stages) =>
  Object.assign(
    {
      waiting: Math.round(waiting),
      model_at_work: Math.round(working),
      tools: Math.round(tools),
      rest: Math.round(rest),
    },
    reasoning !== undefined && { reasoning_at_most: Math.round(reasoning) },
  )

/** Where the time of one job went on both sides, in ms. */
export const timeOf = ({ card: { model, stages } }: Brief) => {
  if (stages) return { without: partsOf(stages[0]), with: partsOf(stages[1]) }
  return model ? NO_PARTS : NO_AI
}

/** What the page of a whole job compares first. */
const firstOf = (time: MeasureId): MeasureId[] => [
  'price',
  'right',
  'factsAnswer',
  time,
  'reasoned',
  'requests',
]

/** One measure in a line: `Price: $0.10 without, $0.08 with, 25% cheaper (better)`. */
export function measureLine({ language, say }: Reader, row: Filled): string {
  const { id, sides } = row
  const [without, own] = sides.map((side) => valueOf(language, id, side))
  const judgement = judgementOf(language, row)
  return [
    `${NAMES[id][language]}: ${without} ${say('without', 'sem')}, ${own} ${say('with', 'com')}, ${differenceOf(language, row)}`,
    judgement && `(${judgement})`,
  ]
    .filter(Boolean)
    .join(' ')
}

/** The lines of a test in which an AI worked: the first measures, or `all` of them; none for a test of texts. */
export function jobLines(reader: Reader, { card, answer, time = 'total' }: Brief, all = false): string[] {
  if (!card.model) return []
  const first = firstOf(time)
  return card.rows
    .filter(isFilled)
    .filter(({ id }) => all || first.includes(id))
    .toSorted((a, b) => (all ? 0 : first.indexOf(a.id) - first.indexOf(b.id)))
    .map((row) => {
      const out = row.id === 'right' ? answer?.leftOut?.[reader.language] : undefined
      return [measureLine(reader, row), out].filter(Boolean).join('. ')
    })
}
