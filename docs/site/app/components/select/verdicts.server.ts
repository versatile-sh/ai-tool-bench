import type { Choice } from '../../../src/data/choices.ts'
import { leanOf } from '../../../src/data/situation.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { best, type Dearer } from '../best/data.server.ts'
import { briefScoreOf } from '../score/data.server.ts'
import { headlineOf, share } from '../score/words.ts'
import { beyond, type Beyond } from './beyond.server.ts'
import { groupsOf, SECOND, select, type CallRow, type Select } from './data.server.ts'

/** How much of a whole is there, in per cent: what is still in the text, or what the job costs beside the same job without it. */
export type Part = { of: 'text' | 'price'; is: number }

/** One thing that our own program calls, asks about or never calls: the result in a few words, and behind a click the rest. */
export type Verdict = {
  id: string
  name: Words
  tool?: string
  ours?: boolean
  /** What somebody does with it, where the name does not say it. */
  at?: Words
  tone: Tone
  badge: Words
  part?: Part
  said: Words[]
  right?: Omit<NonNullable<Choice['right']>, 'test'>
  /** Set for a question about code, which is no command and no pasted text. */
  question?: boolean
  /** True where the program does it only from its next version on. */
  next?: boolean
  test?: { name: Words; href: string }
}

export type Verdicts = Record<'on' | 'asks' | 'never', Verdict[]>

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

const listed = (all: Words[]): Words =>
  both((language) =>
    new Intl.ListFormat(language, { type: 'conjunction' }).format(all.map((one) => one[language])),
  )

/** The start that all names share, up to the last space: "Graphify for ". */
function sharedStart([first = '', ...rest]: string[]): string {
  const words = first.split(' ')
  const same = words.findIndex((_, at) => {
    const start = `${words.slice(0, at + 1).join(' ')} `
    return !rest.every((name) => name.startsWith(start))
  })
  return same > 0 ? `${words.slice(0, same).join(' ')} ` : ''
}

/** Several names as one: the start that they share once, then the rest of each. */
export function joined(names: Words[]): Words {
  const [first] = names
  if (!first || names.length === 1) return first ?? both(() => '')
  return both((language) => {
    const start = sharedStart(names.map((name) => name[language]))
    const rest = names.map((name) => both(() => name[language].slice(start.length)))
    return `${start}${listed(rest)[language]}`
  })
}

const HUNDRED = 100

const priceOf = (change: number): Part => ({ of: 'price', is: HUNDRED + change })

/** What is still in the text, where somebody counted it. */
export const textOf = (facts: CallRow['facts']): Part | undefined =>
  facts && { of: 'text', is: (HUNDRED * facts.kept) / facts.of }

const NO_NUMBER: Words = { en: 'proven', 'pt-br': 'comprovada' }

/** What a call shares with the others of its line. */
const together = ({ id, kind, test, to, right }: CallRow): string =>
  kind ? `${to.en} ${test?.href ?? right?.test}` : right ? `${to.en} ${right.test}` : id

/** What is on or asks, with the calls of one test as one line: the questions to a map, or a page read and pasted. */
export function calledOf(rows: CallRow[], standing: 'on' | 'asks'): Verdict[] {
  const own = rows.filter((row) => row.standing === standing)
  return groupsOf(own, together).flatMap(([id, all]): Verdict[] => {
    const [first] = all
    if (!first) return []
    const asked = all.filter(({ kind }) => kind)
    const [shortest = first] = all.toSorted((a, b) => a.name.en.length - b.name.en.length)
    const { brief } = first
    return [
      {
        id,
        name: asked.length > 1 ? joined(asked.map(({ name }) => name)) : shortest.name,
        tool: first.tool,
        ours: first.ours,
        at: first.second ? SECOND : undefined,
        tone: standing === 'on' ? 'good' : 'even',
        badge: brief ? both((language) => `${brief.number[language]} ${brief.of[language]}`) : NO_NUMBER,
        part: first.priced ? priceOf(first.change) : textOf(first.facts),
        said: [first.why],
        right: first.right,
        question: asked.length > 0,
        next: first.next,
        test: first.test,
      },
    ]
  })
}

const dearerOf = ({ tool, name, job, change, why, right, test }: Dearer): Verdict => ({
  id: tool,
  name: both(() => name),
  tool,
  at: job,
  tone: 'bad',
  badge: both((language) =>
    language === 'en' ? `${share(language, change)} more expensive` : `${share(language, change)} mais caro`,
  ),
  part: priceOf(change),
  said: why ? [why] : [],
  right,
  test,
})

const LOSES: Words = { en: 'something gets lost', 'pt-br': 'algo se perde' }

/** The calls of one tool whose text loses something, as one line; behind it what each of them loses. */
const losingOf = (rows: CallRow[]): Verdict[] =>
  groupsOf(
    rows.filter(({ standing, reason, tool }) => standing === 'off' && reason === 'no-quality' && tool),
    ({ tool = '' }) => tool,
  ).flatMap(([tool, own]): Verdict[] => {
    const typed = groupsOf(own, (row) => row.typed?.en ?? row.id).flatMap(([, [first]]) => first ?? [])
    const [first] = typed
    if (!first) return []
    return [
      {
        id: `${tool} loses`,
        name: typed.length > 1 ? joined(typed.map(({ name }) => name)) : first.name,
        tool,
        tone: 'bad',
        badge: LOSES,
        part: textOf(first.facts),
        said:
          typed.length > 1
            ? typed.map(({ typed: command, name, loses, said }) =>
                both((language) => `\`${(command ?? name)[language]}\`: ${(loses ?? said)[language]}.`),
              )
            : [first.why],
        test: first.test,
      },
    ]
  })

const UNPROVEN: Words = { en: 'no clear saving', 'pt-br': 'sem economia clara' }

/** The label of the test itself where its result leans one way, so that both pages call it the same. */
function openLabel({ tool, test }: CallRow): Words {
  const answer = tool && test && briefScoreOf(test.href.split('/').at(-1) ?? '', tool)?.answer
  if (!answer || !leanOf(answer)) return UNPROVEN
  const said = headlineOf(answer)
  return both((language) => said[language].charAt(0).toLowerCase() + said[language].slice(1))
}

/** The questions to a tool that won with other questions, and does not with these. */
const unprovenOf = (rows: CallRow[]): Verdict[] =>
  rows
    .filter(({ standing, reason, kind }) => standing === 'off' && reason === 'no-saving' && kind)
    .map((row) => ({
      id: row.id,
      name: row.name,
      tool: row.tool,
      tone: 'even',
      badge: openLabel(row),
      part: row.priced ? priceOf(row.change) : undefined,
      said: [row.why],
      right: row.right,
      test: row.test,
    }))

const beyondOf = ({ id, tested, tool, lost, said, test }: Beyond): Verdict => ({
  id,
  name: tested,
  tool,
  tone: lost.tone,
  badge: lost.text,
  said,
  test,
})

/** Everything of the block in its order: what costs more, what loses, what has no proof. */
export function verdictsOf({ rows }: Pick<Select, 'rows'>, dearer: Dearer[], others: Beyond[]): Verdicts {
  const paid = dearer.toSorted((a, b) => b.change - a.change)
  return {
    on: calledOf(rows, 'on'),
    asks: calledOf(rows, 'asks'),
    never: [
      ...paid.map(dearerOf),
      ...losingOf(rows).filter(({ tool }) => !paid.some((one) => one.tool === tool)),
      ...unprovenOf(rows),
      ...others.map(beyondOf),
    ],
  }
}

/** What our own program calls by itself, asks about and never calls today; nothing before the benchmark has chosen. */
export function verdicts(): Verdicts | undefined {
  const [found, table] = [select(), best()]
  return found && table && verdictsOf(found, table.dearer, beyond())
}
