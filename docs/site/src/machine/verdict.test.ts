import { describe, expect, test } from 'bun:test'
import { evalList } from '../data/evals.server.ts'
import { SITUATIONS, situationId } from '../data/situation.ts'
import { MEANINGS } from './meanings.ts'
import { verdictOf, type Verdict } from './verdict.server.ts'

/** What each verdict may stand on. The verdict itself is the one of the rule of the colours. */
const BEHIND: Partial<Record<Verdict['id'], string[]>> = {
  yes: ['saves', 'saves-work-open', 'shorter-whole-job-open'],
  no: ['costs-more', 'work-got-worse'],
  unproven: [
    'no-clear-difference',
    'probably-saves',
    'probably-costs-more',
    'too-few',
    'first-part',
    'saves-loses',
    'saves-work-open',
  ],
  'almost-none': ['almost-no-change'],
}

const all = evalList().map(({ id, tool, model }) => ({
  id,
  verdict: verdictOf(id, tool),
  judged: model !== undefined && model !== 'none',
}))

describe('the verdict of a test for programs', () => {
  test('keeps its name and its colour, and says beside them what stands behind it', () => {
    const compared = all.filter(({ verdict }) => verdict.situation)
    expect(compared.length).toBeGreaterThan(20)
    for (const { id, verdict } of compared)
      expect([id, BEHIND[verdict.id]]).toEqual([id, expect.arrayContaining([verdict.situation])])
  })

  test('says how much was tested, with sessions only where an AI ran', () => {
    for (const { id, verdict, judged } of all) {
      if (!verdict.situation) continue
      expect([id, (verdict.tested?.examples ?? 0) > 0]).toEqual([id, true])
      expect([id, (verdict.tested?.sessions ?? 0) > 0]).toEqual([id, judged])
      if (judged) expect([id, verdict.tested?.whole_jobs]).toEqual([id, true])
    }
  })

  test('claims no test where there was none', () => {
    const none = verdictOf('a-test-that-is-not-there', 'rtk')
    expect(none).toMatchObject({
      id: 'no-result',
      word: { en: 'Not tested yet', 'pt-br': 'Ainda sem teste' },
    })
    expect([none.situation, none.tested]).toEqual([undefined, undefined])
  })

  test('has a meaning for every situation in both languages', () => {
    for (const name of SITUATIONS.map(situationId))
      expect(MEANINGS.situations[name]).toEqual({
        en: expect.stringMatching(/\w\.$/),
        'pt-br': expect.stringMatching(/\w\.$/),
      })
  })
})
