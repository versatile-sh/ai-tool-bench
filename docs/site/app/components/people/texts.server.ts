import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { parse } from 'smol-toml'
import { wordingsOf } from '../../../src/data/requests.server.ts'
import { isRecord } from '../../../src/data/stamped.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { skillSuite } from '../../../src/suites.ts'
import type { Opened } from './address.ts'
import type { Amount, SideId } from './result.ts'
import { caseOfSkill, sessionsOf } from './tested.server.ts'
import { codeFirst, pagesOf, type Page, type Wanted } from '../before-after-pages.ts'
import { answersOf, notesOf, type Note, type Notes } from './texts.ts'

/** The file with the answers of a job that hands in no text: they stand beside those of Claude alone. */
const ANSWERS: Record<string, string> = {
  'blast-radius': 'verdicts.txt',
  'code-review-and-quality': 'review.txt',
}

const TESTS = 'sessions/skills'
const SAFE_NAME = /^[\w][\w-]*$/
const PUBLISHED = /^proof\/[\w-]+\/[\w-]+\/[\w.]+\/[\w-]+\.(?:diff|txt)$/

/** A fact as the judge names it, and as a reader sees it. */
type Named = Note & { shown: string }

export type Fact = Named & { kept: boolean }

/** One text as one side wrote it, beside the text that it was given. */
export type Text = {
  job: string
  side: SideId
  way: string
  /** The wordings of the job; `wrong` marks those whose text on this side did not pass. */
  ways: { id: string; wrong: boolean }[]
  asked?: string
  pages: Page[]
  notes: Notes
  counts: Record<string, Amount>
  /** What Claude alone answered for the same wording, where that is what stands at the left. */
  beside?: { counts: Record<string, Amount>; right: boolean }
  failed: string[]
  /** What Claude alone reached for the same wording, beside the counts of this text. */
  alone?: Record<string, Amount>
  /** What stands at the right is a program, so its files are in the order in which one reads code. */
  program?: true
  /** The facts of the old text by name, when the list at hand is as long as the one that the judge used. */
  facts?: Fact[]
}

const read = (path: string): string | undefined => (existsSync(path) ? readFileSync(path, 'utf8') : undefined)

const listOf = (value: unknown): unknown[] => (Array.isArray(value) ? value : [])
const textsOf = (value: unknown): string[] =>
  listOf(value).filter((entry): entry is string => typeof entry === 'string')
const recordsOf = (value: unknown): Record<string, unknown>[] => listOf(value).filter(isRecord)
const firstWay = (needs = ''): string => (needs.split('|')[0] ?? '').trim()
const plain = (way: string): string => way.replace(/^[ *]+|[ *]+$/g, '')
/** A way that ends in a star stands for every word that begins like it, so a reader sees that it goes on. */
const begun = (way: string): string => (way.endsWith('*') ? `${plain(way)}…` : plain(way))

type Listed = { facts: Named[]; quotes: string[] }

/** The facts that a text must keep, under the names that the judge gives them. */
function factsIn(source: string): Listed {
  const facts: Named[] = []
  const quotes: string[] = []
  for (const text of recordsOf(parse(source)['texts'])) {
    const file = String(text['file'])
    const add = (name: string, shown = name) => facts.push({ file, name, shown })
    for (const fact of recordsOf(text['facts'])) {
      add(String(fact['name']))
      if (typeof fact['quote'] === 'string') quotes.push(fact['quote'])
    }
    for (const table of recordsOf(text['tables'])) {
      const title = String(table['name'])
      const [keys, values] = [textsOf(table['keys']), textsOf(table['values'])]
      for (const [index, key] of keys.entries()) {
        const ways = [firstWay(key), firstWay(values[index])]
        const said = (each: (way: string) => string) => `${title}: ${ways.map(each).join(', ')}`
        add(said(plain), said(begun))
      }
    }
    for (const first of textsOf(text['fine'])) add(`the paragraph: ${first}`)
    if (file.endsWith('.go')) add('the code')
  }
  return { facts, quotes }
}

function listedOf(skill: string, job: string): Listed {
  const source = read(join(dataRoot(), TESTS, skill, 'tasks', job, 'check', 'facts.toml'))
  if (!source) return { facts: [], quotes: [] }
  try {
    return factsIn(source)
  } catch (error) {
    console.warn(`bench: the facts of ${skill}/${job} could not be read: ${String(error)}`)
    return { facts: [], quotes: [] }
  }
}

/** The words that the judge counts, one to a line; without its list only the ones it names in a text are known. */
const wordsOf = (skill: string): string[] =>
  (read(join(dataRoot(), TESTS, skill, 'judge', 'marks.txt')) ?? '')
    .split('\n')
    .filter((line) => line !== '' && !line.startsWith('#'))

const published = (test: string, path: string | undefined): string | undefined =>
  path && PUBLISHED.test(path) ? read(join(dataRoot(), skillSuite.cases, test, path)) : undefined

/** One published text of a job, as `side` wrote it for the wording `way`; the first wording when none is named. */
export function textOf(skill: string, job: string, side: SideId, way?: string): Text | undefined {
  const entry = caseOfSkill(skill)
  if (!entry || !SAFE_NAME.test(skill) || !SAFE_NAME.test(job)) return undefined
  const answers = ANSWERS[skill]
  const shown = answers && side === 'alone' ? 'skill' : side
  const sessions = sessionsOf(entry).filter((session) => session.job === job)
  const own = sessions
    .filter((session) => session.side === shown)
    .toSorted((a, b) => Number(a.way) - Number(b.way))
  const session = own.find((one) => one.way === way) ?? own[0]
  const changes = session && published(entry.id, session.changes)
  if (!session || changes === undefined) return undefined
  const without = sessions.find((one) => one.side === 'alone' && one.way === session.way)
  const alone = answers && without
  const first = alone && published(entry.id, alone.changes)
  const notes = notesOf(published(entry.id, session.notes) ?? '')
  const { facts, quotes } = listedOf(skill, job)
  const listed = wordsOf(skill)
  const program = !answers && listed.length === 0 && facts.length === 0
  const wanted: Wanted = {
    words: new Set([...listed, ...notes.left.map(({ name }) => name)]),
    quotes,
  }
  const wantedFacts = (session.counts['kept']?.of ?? 0) - notes.added.length
  const gone = new Set(notes.lost.map(({ file, name }) => `${file}: ${name}`))
  return {
    job,
    side: shown,
    way: session.way,
    ways: own.map((one) => ({ id: one.way, wrong: one.failed.length > 0 })),
    asked: wordingsOf(job, entry.id)
      .find(({ id }) => id === session.way)
      ?.text.trim(),
    pages:
      answers && first !== undefined
        ? [answersOf(answers, first, changes)]
        : program
          ? codeFirst(pagesOf(changes, wanted))
          : pagesOf(changes, wanted),
    ...(program && { program }),
    ...(without && shown !== 'alone' && { alone: without.counts }),
    ...(alone && { beside: { counts: alone.counts, right: alone.failed.length === 0 } }),
    notes,
    counts: session.counts,
    failed: session.failed,
    ...(facts.length > 0 &&
      facts.length === wantedFacts && {
        facts: facts
          .map((fact) => Object.assign({ kept: !gone.has(`${fact.file}: ${fact.name}`) }, fact))
          .toSorted((a, b) => Number(a.kept) - Number(b.kept)),
      }),
  }
}

/** The text that the address shows; a name that is not a text shows the example. */
export const openedText = (skill: string, { job, side, way }: Opened, example?: string): Text | undefined =>
  (job && textOf(skill, job, side, way)) || (example ? textOf(skill, example, side) : undefined)
