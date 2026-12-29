import type { Case, Pass } from '../../../src/data/model.ts'
import { isFilled, METRICS, scorecard, type Measured } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import { suiteData } from '../../../src/data/store.server.ts'
import { instrumentCases } from '../../../src/data/tools.ts'
import { suites } from '../../../src/suites.ts'
import { resultOf } from '../people/result.server.ts'
import type { Finding, Result } from '../people/result.ts'
import { TESTED } from '../people/result-words.ts'
import { armsOf, caseOfSkill } from '../people/tested.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { fiveOf, type Asked, type Five, type FiveId, type State } from './numbers.ts'

/** What people already have, for tools that are proven against nothing installed and not against that. */
const RIVALS: Record<string, Words> = {
  'ai-memory': {
    en: 'the memory Claude Code already has',
    'pt-br': 'a memória que o Claude Code já tem',
  },
}

/** The check of the benchmark itself compares two equal sides, so nobody is better there. */
const isInstrument = (test: string, tool: string): boolean =>
  suites.some((suite) =>
    instrumentCases(suite, suiteData(suite).cases).some((entry) => entry.id === test && entry.tool === tool),
  )

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

const capitals = (words: Words): Words => ({ en: capital(words.en), 'pt-br': capital(words['pt-br']) })

/** The strip of one test of a tool; nothing where its tests ask something that is no number of ours. */
export function fiveOfTest(test: string, tool: string): Five | undefined {
  const score = briefScoreOf(test, tool)
  if (!score?.answer || score.unused || isInstrument(test, tool)) return undefined
  const { card, answer, task } = score
  const unnamed = card.model && card.rows.some((row) => row.id === 'right' && isFilled(row) && row.unasked)
  const five = fiveOf(card.rows, card.model, {
    answer,
    rival: RIVALS[tool],
    many: card.model ? undefined : task?.kept,
    ...(unnamed && task && { right: capitals(task.kept) }),
  })
  return five.cells.some(({ sides }) => sides) ? five : undefined
}

const PURPOSE: Record<Finding, Asked['purpose']> = {
  better: 'better',
  worse: 'worse',
  caught: 'worse',
  same: 'open',
  open: 'open',
}

const FOUND: Record<Finding, State> = {
  better: 'better',
  worse: 'worse',
  caught: 'doubt',
  same: 'held',
  open: 'open',
}

/** What the three sides of the page count, with the same words. */
function countedOf(name: string, { totals, findings }: Result): Asked['counted'] {
  if (!totals) return undefined
  const { count, sides } = totals.main
  const words = TESTED[name]?.counted?.[count] ?? { en: count, 'pt-br': count }
  return {
    name: capitals(words),
    state: FOUND[findings.skill],
    sides: [
      { value: sides.alone.right, of: sides.alone.of },
      { value: sides.skill.right, of: sides.skill.of },
    ],
  }
}

const TYPICAL: Partial<Record<FiveId, string>> = {
  price: METRICS.price,
  wait: METRICS.modelTime,
  reasoned: METRICS.reasoned,
  read: METRICS.text,
  written: METRICS.written,
}

/** Claude alone and the skill in the measures that every test of whole jobs shares. */
function measuredOf(entry: Case, alone: string, skill: string): Measured {
  const pair = entry.comparisons.find(({ arm, against }) => arm === skill && against === alone)
  const [check] = pair?.outcomes ?? []
  const passed = (arm: string): Pass | undefined =>
    check && entry.standings.find((one) => one.arm === arm)?.quality[check.name]
  const [without, own] = [passed(alone), passed(skill)]
  return {
    model: true,
    ...(check &&
      without &&
      own && { right: { sides: [without, own], verdict: check.verdict, interval: check.interval } }),
    mean: (metric, side) =>
      entry.standings.find(({ arm }) => arm === [alone, skill][side])?.scores[metric]?.mean,
    compared: (metric) => {
      const { verdict, interval } = pair?.metrics[metric] ?? {}
      return { verdict, interval }
    },
  }
}

/** The strip of a tested skill against Claude alone, with no winner where one plain sentence is proven better. */
export function fiveOfSkill(name: string): Five | undefined {
  const entry = caseOfSkill(name)
  const arms = entry && armsOf(entry)
  const result = resultOf(name)
  if (!entry || !arms || !result) return undefined
  const pair = entry.comparisons.find(({ arm, against }) => arm === arms.skill && against === arms.alone)
  const { skill, versus } = result.findings
  return fiveOf(scorecard(measuredOf(entry, arms.alone, arms.skill)).rows, true, {
    purpose: skill === 'better' && versus === 'worse' ? 'open' : PURPOSE[skill],
    typical: Object.fromEntries(
      Object.entries(TYPICAL).flatMap(([id, metric]) => {
        const change = pair?.metrics[metric]?.typicalChange
        return change === undefined ? [] : [[id, change]]
      }),
    ),
    many: TESTED[name]?.jobs.many,
    counted: countedOf(name, result),
  })
}
