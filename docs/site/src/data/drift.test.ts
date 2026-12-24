import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { existsSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { entries } from '../../app/components/results/list.server.ts'
import { asideOf, leadOf, type Speech } from '../../app/components/results/words.ts'
import { briefScoreOf } from '../../app/components/score/data.server.ts'
import { sentenceOf as scoreSentence, shortOf } from '../../app/components/score/words.ts'
import { en } from '../i18n/en.ts'
import { invented } from '../machine/invented.ts'
import { trial } from '../machine/trial.ts'
import { suites } from '../suites.ts'
import { sentenceOf } from './answers.ts'
import { candidatesOf, judged } from './answers.server.ts'
import { dataRoot } from '../root.ts'

const speech: Speech = { language: 'en', tag: 'en', t: (english) => english, copy: en }

const ON_THESE = /quality held on these jobs|these jobs still pass|nothing lost on these jobs/
const ANYWHERE = /quality held(?! on these jobs)|still passes|work is still done|work held up/
const MOST = /in most (?:examples|of the examples that changed \([\d,]+ did not\))/

function verdictsOf(page: string): Map<string, string> {
  const found = page.matchAll(/^### (.+)\n[\s\S]*?^\*\*Verdict: (.+?)\*\*$/gm)
  return new Map(Array.from(found, ([, sides, verdict]) => [sides!, verdict!]))
}

function saidFor(test_: string, tool: string): string[] {
  const listed = entries().filter((entry) => entry.test === test_ && entry.tool === tool)
  const score = briefScoreOf(test_, tool)
  const answer = score?.answer
  const kept = score?.task?.kept.en ?? 'facts'
  const short = answer ? [scoreSentence('en', answer, kept), shortOf('en', answer, kept)] : []
  return [
    ...listed.flatMap((entry) => asideOf(entry, speech).concat(leadOf(entry, speech))),
    ...short.map(({ before, figure, after }) => `${before}${figure}${after}`),
  ]
}

type Page = { id: string; verdicts: string[]; main?: string; own: string; said: string[] }

/** Every test that has a result page now, with the verdicts of that page and what the site says about the test. */
const pagesNow = (): Page[] =>
  suites.flatMap((suite) =>
    candidatesOf(suite).flatMap((candidate) => {
      const file = join(dataRoot(), suite.results, `${candidate.group.id}.md`)
      if (!existsSync(file) || !candidate.reference) return []
      const verdicts = verdictsOf(readFileSync(file, 'utf8'))
      const { versus, simple: _simple, ...plain } = judged(candidate).facts
      const full = sentenceOf(judged(candidate).facts).en
      const own = sentenceOf(versus ? Object.assign(plain, { state: versus.state }) : plain).en
      return [
        {
          id: candidate.group.id,
          verdicts: [...verdicts.values()],
          main: verdicts.get(`${candidate.side.arm} vs ${candidate.reference.arm}`),
          own,
          said: saidFor(candidate.group.id, candidate.group.tool).concat(full, own),
        },
      ]
    }),
  )

/** What the site says about a held quality in the form that the result page does not use. */
const otherReach = (pages: Page[]): string[] =>
  pages.flatMap(({ id, verdicts, said }) => {
    const narrow = verdicts.some((verdict) => /quality held on these jobs/.test(verdict))
    const wide = verdicts.some((verdict) => /quality held(?! on these jobs)/.test(verdict))
    const against = narrow ? ANYWHERE : wide ? ON_THESE : undefined
    return said.filter((sentence) => against?.test(sentence)).map((sentence) => `${id}: ${sentence}`)
  })

/** The tests in which the site and the result page count the unchanged examples differently. */
const otherCount = (pages: Page[]): { id: string; theirs: string; ours: string }[] =>
  pages.flatMap(({ id, main, own }) => {
    const [theirs, ours] = [main, own].map((sentence) => sentence?.match(MOST)?.[0])
    return theirs && ours && theirs !== ours ? [{ id, theirs, ours }] : []
  })

const published = pagesNow()

describe('the sentences of the site beside the ones of the result pages', () => {
  test('never claim a quality further than their result page does', () => {
    expect(otherReach(published)).toEqual([])
  })

  test('count the unchanged examples of a verdict as their result page does', () => {
    expect(otherCount(published)).toEqual([])
  })

  describe.each([
    { general: false, right: 'quality held on these jobs', wrong: 'quality held' },
    { general: true, right: 'quality held', wrong: 'quality held on these jobs' },
  ])('in an invented test whose page says $right', ({ general, right, wrong }) => {
    const verdict = 'shorter output in most of the examples that changed'
    const { begin, end } = trial(
      invented({
        id: 'toon-json',
        general,
        says: 'shorter output',
        wanted: [9, 9, 9],
        sides: [
          { name: 'raw', role: 'baseline', values: [100, 100, 100] },
          { name: 'toon', role: 'candidate', values: [50, 50, 100] },
        ],
      }),
    )
    beforeAll(begin)
    afterAll(end)

    const pagesWith = (count: number, quality: string): Page[] => {
      const page = `### toon vs raw\n\n**Verdict: ${verdict} (${count} did not), and ${quality}.**\n`
      writeFileSync(join(dataRoot(), 'results/toon-json.md'), page)
      return pagesNow()
    }

    test('nothing is found while both say the same', () => {
      const pages = pagesWith(1, right)
      expect(pages).toHaveLength(1)
      expect([otherReach(pages), otherCount(pages)]).toEqual([[], []])
    })

    test('another reach and another count are found', () => {
      const pages = pagesWith(2, wrong)
      expect(otherReach(pages)).not.toEqual([])
      expect(otherCount(pages)).toMatchObject([{ id: 'toon-json' }])
    })
  })
})
