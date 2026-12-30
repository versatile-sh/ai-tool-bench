import { firstPartOf } from '../../../src/data/first-part.ts'
import type { Case, Comparison, Item } from '../../../src/data/model.ts'
import { askedIn } from '../../../src/data/proofs.ts'
import { linkTo } from '../../../src/data/proof.server.ts'
import { wordingsOf } from '../../../src/data/requests.server.ts'
import { suiteData } from '../../../src/data/store.server.ts'
import { skillSuite } from '../../../src/suites.ts'
import type { Tone } from '../../figures/state.tsx'
import {
  brokenPromise,
  failuresIn,
  findingOf,
  ordered,
  percentOf,
  SIDES,
  TONES,
  type Amount,
  type Job,
  type Measure,
  type OfSides,
  type Promise,
  type Result,
  type SideId,
  type Total,
} from './result.ts'
import { LOST } from './result-words.ts'
import { armsOf, caseOfSkill, sessionsOf, type Session } from './tested.server.ts'

const RIGHT = 'right answer'
const PRICE = 'cost in dollars'
const WAIT = 'time waiting for the model in ms'

/** The times that a test may compare: the wait, which is fair to all sides, before the whole time. */
const TIMES = [WAIT, 'total time in ms']

const timeOf = ({ metrics }: Comparison): string =>
  TIMES.find((name) => (metrics[name]?.verdict ?? 'not asked') !== 'not asked') ?? WAIT

/** The measures beside the one that decides and its second number. */
const besideOf = (time: string): Pick<Measure, 'metric' | 'kind'>[] => [
  { metric: PRICE, kind: 'price' },
  { metric: time, kind: 'time' },
  { metric: 'thinking tokens', kind: 'tokens' },
  { metric: 'requests', kind: 'count' },
]

/** What the page of a test promised before its first session, where it asks for more than the engine. */
const PROMISES: Record<string, Promise> = {
  'skill-unslop': { wins: 11, of: 12 },
  'skill-blast-radius': { wins: 11, of: 12 },
}

const SHARE = /_pct$/

const everySide = <T>(of: (side: SideId) => T | undefined): OfSides<T> | undefined => {
  const [alone, sentence, skill] = SIDES.map(of)
  return alone === undefined || sentence === undefined || skill === undefined
    ? undefined
    : { alone, sentence, skill }
}

const known = <T>(of: (side: SideId) => T | undefined): Partial<OfSides<T>> =>
  Object.fromEntries(
    SIDES.flatMap((side) => {
      const value = of(side)
      return value === undefined ? [] : [[side, value]]
    }),
  )

const averageOf = (values: number[]): number => values.reduce((sum, value) => sum + value, 0) / values.length

const worded = (check: string): boolean => check in LOST

type Pairs = Record<'sentence' | 'skill' | 'versus', Comparison>

function pairsOf(entry: Case, arms: OfSides<string>): Pairs | undefined {
  const pair = (side: SideId, against: SideId) =>
    entry.comparisons.find((one) => one.arm === arms[side] && one.against === arms[against])
  const [sentence, skill, versus] = [
    pair('sentence', 'alone'),
    pair('skill', 'alone'),
    pair('skill', 'sentence'),
  ]
  return sentence && skill && versus ? { sentence, skill, versus } : undefined
}

const PROVEN: Partial<Record<string, Tone>> = { improves: 'good', worsens: 'bad' }
const JUDGED: Partial<Record<string, Tone>> = { better: 'good', worse: 'bad' }

function measuresOf(entry: Case, arms: OfSides<string>, pairs: Pairs, promise?: Promise): Measure[] {
  const shares = entry.metrics
    .filter(({ field, yesNo }) => !yesNo && SHARE.test(field ?? ''))
    .slice(0, 2)
    .map(({ name }) => ({ metric: name, kind: 'share' as const }))
  return [...shares, ...besideOf(timeOf(pairs.skill))].flatMap(({ metric, kind }, index) => {
    const spec = entry.metrics.find(({ name }) => name === metric)
    const values = everySide(
      (side) => entry.standings.find(({ arm }) => arm === arms[side])?.scores[metric]?.mean,
    )
    if (!spec || !values) return []
    const tones = Object.fromEntries(
      (['sentence', 'skill'] as const).flatMap((side) => {
        const kept = index > 0 || side !== 'skill' || !brokenPromise(pairs[side], metric, promise)
        const tone = kept ? PROVEN[pairs[side].metrics[metric]?.verdict ?? ''] : undefined
        return tone ? [[side, tone]] : []
      }),
    )
    const typical = known((side) =>
      side === 'alone' ? undefined : pairs[side].metrics[metric]?.typicalChange,
    )
    return [
      {
        metric,
        kind,
        better: spec.better,
        values,
        tones,
        typical,
        ranges: known((side) => (side === 'alone' ? undefined : pairs[side].metrics[metric]?.interval)),
        ...(index === 0 && { decides: true as const }),
      },
    ]
  })
}

/** The sum of one count over every session of each side. */
function totalOf(sessions: Session[], count: string, tones: Total['tones']): Total | undefined {
  const sides = everySide((side) => {
    const counts = sessions.filter((one) => one.side === side).flatMap((one) => one.counts[count] ?? [])
    if (counts.length === 0) return undefined
    return {
      right: counts.reduce((sum, { right }) => sum + right, 0),
      of: counts.reduce((sum, { of }) => sum + of, 0),
    }
  })
  return sides && { count, sides, tones }
}

const countIn = (entry: Case, metric: string): string =>
  (entry.metrics.find(({ name }) => name === metric)?.field ?? '').replace(SHARE, '')

function totalsOf(entry: Case, sessions: Session[], measures: Measure[]): Result['totals'] {
  const [main, kept] = measures
    .filter(({ kind }) => kind === 'share')
    .map(({ metric, tones }) => totalOf(sessions, countIn(entry, metric), tones))
  return main && { main, ...(kept && { kept }) }
}

function rightOf(entry: Case, arms: OfSides<string>, pairs: Pairs): Result['right'] {
  const sides = everySide((side) => entry.standings.find(({ arm }) => arm === arms[side])?.quality[RIGHT])
  if (!sides) return undefined
  const tones = Object.fromEntries(
    (['sentence', 'skill'] as const).flatMap((side) => {
      const tone = JUDGED[pairs[side].outcomes.find(({ name }) => name === RIGHT)?.verdict ?? '']
      return tone ? [[side, tone]] : []
    }),
  )
  return { sides, tones }
}

/** The average of one count over the wordings of a job. */
function countOf(sessions: Session[], name: string): Amount | undefined {
  const counts = sessions.flatMap((session) => session.counts[name] ?? [])
  return counts.length > 0
    ? { right: averageOf(counts.map(({ right }) => right)), of: averageOf(counts.map(({ of }) => of)) }
    : undefined
}

type Told = {
  entry: Case
  arms: OfSides<string>
  sessions: Session[]
  metric: string
  time: string
  count: string
}

function jobOf({ entry, arms, sessions, metric, time, count }: Told, item: Item): Job[] {
  const values = everySide((side) => item.metrics[metric]?.[arms[side]])
  if (!values) return []
  const own = sessions.filter(({ job }) => job === item.id)
  const ofSide = (side: SideId) => own.filter((session) => session.side === side)
  const against = (name: string) =>
    percentOf(item.metrics[name]?.[arms.alone], item.metrics[name]?.[arms.skill])
  return [
    {
      id: item.id,
      asked: askedIn(wordingsOf(item.id, entry.id).map(({ text }) => text)),
      counts: known((side) => countOf(ofSide(side), count)),
      values,
      passed: known((side) => item.outcomes[RIGHT]?.[arms[side]]),
      price: against(PRICE),
      time: against(time),
      failures: failuresIn(own, worded),
    },
  ]
}

/** What the test of a skill found, ready for its page; undefined while the skill has no published test. */
export function resultOf(name: string): Result | undefined {
  const entry = caseOfSkill(name)
  const arms = entry && armsOf(entry)
  const pairs = entry && arms && pairsOf(entry, arms)
  if (!entry || !arms || !pairs) return undefined
  const promise = PROMISES[entry.id]
  const measures = measuresOf(entry, arms, pairs, promise)
  const main = measures.find(({ decides }) => decides)
  if (!main) return undefined
  const sessions = sessionsOf(entry)
  const count = countIn(entry, main.metric)
  const told = { entry, arms, sessions, metric: main.metric, time: timeOf(pairs.skill), count }
  const loaded = entry.arms.find(({ name: arm }) => arm === arms.skill)?.toolRuns
  const { better: wins = 0, worse: losses = 0 } = pairs.skill.metrics[main.metric] ?? {}
  const example = entry.harness.example
  return {
    id: entry.id,
    first: firstPartOf(entry.harness.provisional ?? entry.declared?.provisional),
    promise,
    wins,
    losses,
    findings: {
      sentence: findingOf(pairs.sentence, main.metric),
      skill: findingOf(pairs.skill, main.metric, promise),
      versus: findingOf(pairs.versus, main.metric),
    },
    failures: failuresIn(sessions, worded),
    measures,
    totals: totalsOf(entry, sessions, measures),
    right: rightOf(entry, arms, pairs),
    ...(loaded && { loaded: { used: loaded.used, of: loaded.of } }),
    sessions: sessions.length,
    model: entry.harness.model,
    jobs: ordered(
      entry.items.flatMap((item) => jobOf(told, item)),
      example,
    ),
    example,
    limits: entry.limits,
    links: {
      record: linkTo(skillSuite, `${skillSuite.results}/${entry.id}.md`).url,
      test: linkTo(skillSuite, `sessions/skills/${name}/README.md`).url,
    },
  }
}

/** The state of every skill with a published test, by its name. */
export const testedSkills = (): Record<string, Tone> =>
  Object.fromEntries(
    suiteData(skillSuite).cases.flatMap(({ tool }) => {
      const found = resultOf(tool)?.findings.skill
      return found ? [[tool, TONES[found]]] : []
    }),
  )
