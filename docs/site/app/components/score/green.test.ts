import { describe, expect, test } from 'bun:test'
import { evalList, type Eval } from '../../../src/data/evals.server.ts'
import { isSmallLoss } from '../../../src/data/loss.ts'
import { lostIn } from '../../../src/data/proofs.ts'
import { report } from '../../../src/data/report.server.ts'
import { caseOf } from '../../../src/data/store.server.ts'
import { isFilled } from '../../../src/data/scorecard.ts'
import { toneOf, toneOfProof, toneOfRow } from '../../../src/data/tone.ts'
import { suiteById, suites } from '../../../src/suites.ts'
import { choiceRows } from '../best/data.server.ts'
import { homeData } from '../home/data.server.ts'
import { landingData } from '../landing/data.server.ts'
import { digestOf } from '../summary/data.server.ts'
import { scoreOf } from './data.server.ts'
import { jobOf } from './job-cells.tsx'

const CHECKS = new Set(['right', 'factsRead', 'factsAnswer'])

/** The sides whose published check says that the work stayed as good as without anything. */
function heldIn(meta: Eval): { own: boolean; arms: Set<string> } {
  const { base, main } = report(meta)
  const entry = caseOf(suiteById(meta.suite)!, meta.id, meta.tool)!
  const early = meta.model && meta.model !== 'none' && entry.harness.provisional
  const arms = entry.comparisons.flatMap(({ arm, against, outcomes }) => {
    const check = outcomes.find(({ name }) => name === main.lines[0]?.qualityName) ?? outcomes[0]
    const held = check?.verdict === 'held' || check?.verdict === 'better'
    return held && !early && against === base.arm ? [arm] : []
  })
  return { own: arms.includes(main.arm), arms: new Set(arms) }
}

const tests = evalList().flatMap((meta) => {
  const score = scoreOf(meta)
  const { own, arms } = heldIn(meta)
  return score ? [{ meta, score, name: `${meta.tool}/${meta.id}`, held: own, arms }] : []
})

const doubtful = tests.filter(({ held }) => !held)

describe('green in every published test', () => {
  test('is there to look at, with and without the quality held', () => {
    expect(doubtful.length).toBeGreaterThan(0)
    expect(tests.length).toBeGreaterThan(doubtful.length)
  })

  test('says that there is a catch while the quality is not held', () => {
    const green = doubtful.filter(({ score: { answer } }) => {
      const { tone, catch: caught } = toneOf(answer)
      return tone === 'good' && !caught
    })
    expect(green.map(({ name }) => name)).toEqual([])
  })

  test('never stands on a measure of a side whose work got worse', () => {
    const worse = tests.filter(({ score: { answer } }) => answer?.spoiled || answer?.fewer)
    const green = worse.flatMap(({ name, score }) =>
      score.card.rows.flatMap((row) =>
        isFilled(row) && !CHECKS.has(row.id) && toneOfRow(row) === 'good' ? [`${name} ${row.id}`] : [],
      ),
    )
    expect(green).toEqual([])
  })

  test('never stands on an example that lost more than a small part or got fewer right answers', () => {
    const green = tests.flatMap(({ name, score }) =>
      score.proofs.flatMap((proof) => {
        const [without, own] = proof.right ?? []
        const fewer = without && own ? own.passed < without.passed : false
        const worse = score.card.model ? fewer : !isSmallLoss(lostIn(proof))
        const tone = score.card.model ? jobOf('en', 'price', proof)?.tone : toneOfProof(proof)
        return worse && tone === 'good' ? [`${name} ${proof.id}`] : []
      }),
    )
    expect(green).toEqual([])
  })
})

const heldOf = (id: string, tool?: string, arm?: string): boolean =>
  tests.some(
    ({ meta, held, arms }) => meta.id === id && (!tool || meta.tool === tool) && (arm ? arms.has(arm) : held),
  )

describe('green on the pages that sum the tests up', () => {
  test('has a badge on the first page while the quality is not held', () => {
    const tested = new Map(homeData().tools.map(({ tool, test: id }) => [tool, id]))
    const green = landingData().tools.filter(
      (one) => one.tone === 'good' && !one.catch && !heldOf(tested.get(one.tool) ?? '', one.tool),
    )
    expect(green.map(({ tool }) => tool)).toEqual([])
  })

  test('has a catch in a summary while the quality is not held', () => {
    const green = suites.flatMap((suite) =>
      Object.keys(suite.tools).flatMap((tool) => {
        const digest = digestOf(suite.id, tool)
        return (digest?.texts ?? []).flatMap((text) =>
          text.tone === 'good' && !toneOf(text.answer).catch && !heldOf(text.id, tool)
            ? [`${tool}/${text.id}`]
            : [],
        )
      }),
    )
    expect(green).toEqual([])
  })

  test('never stands without a catch in the ranking of all tools while the quality is not held', () => {
    const green = [...choiceRows().values()].filter(({ choice: { named, test: id, side }, toned }) => {
      const held = named ? heldOf(named.test) : heldOf(id, undefined, side)
      return toned.tone === 'good' && !toned.catch && !held
    })
    expect(green.map(({ choice }) => `${choice.tool}/${choice.test}`)).toEqual([])
  })
})
