import table from './select-calls.json'
import { CATEGORIES, NAMES, WHYS, type Why } from './select-names.ts'
import { SOURCE, type Standing } from './select.ts'
import type { Words } from './status.ts'

/** The states of the program by the names that it gives them. */
export const STATES: Record<string, Standing> = {
  On: 'on',
  'Asks you first': 'asks',
  'Waits for a last proof': 'waits',
  'Left alone': 'off',
}

/** What a call stands in for and what measured it, from the units of the program. */
type Facts = {
  /** The tool that it goes to; a way without any tool has none. */
  tool?: string
  /** Set for a flavour that we made. */
  ours?: boolean
  /** The same work without any tool, as the benchmark names it. */
  plain?: string
  /** The command, and the ending of the file where only that kind counts; what is no command has none. */
  typed?: string
  ending?: string
  /** Set for a text that a person pastes. */
  pasted?: boolean
  test?: string
  side?: string
  /** The kind of example that it is about, where the test holds several. */
  kind?: string
}

/** How many whole jobs of a test were right with a call and without it. */
export type Right = { test: string; with: number; without: number; of: number }

type Entry = {
  id: string
  name: string
  category?: string
  why: string
  measured?: string
  right?: Right
}

/** The table that the program writes about itself, `tables/today.json`, with its commit and the facts of its units. */
export type Table = {
  /** The commit of the program; absent while the version of this table is in no commit yet. */
  commit?: string
  /** The version that people can install, by its tag. */
  released: string
  /** The version that this table belongs to, by the tag that it gets. */
  upcoming: string
  /** The calls that this version adds or turns on, by their ids: people get them with the next release. */
  next: string[]
  /** The calls that `setsuzoku start` sets up, by their ids; it asks before the ones that lose something. */
  start: string[]
  today: {
    from: string
    /** The day of the newest recording, such as 2026-12-24. */
    recorded?: string
    states: { state: string; entries: Entry[] }[]
  }
  facts: Partial<Record<string, Facts>>
}

/** The copy of that table. `bun scripts/select-calls.ts CLONE` takes a new one. */
export const TABLE: Table = table

/** One call that the program knows or that was tested for it, with its state and the reason from the table. */
export type Call = Facts &
  Why & {
    id: string
    name: Words
    /** What a person is doing where it helps. */
    category?: Words
    standing: Standing
    /** Set for what the released version does not have yet, or has and does not use. */
    next?: boolean
    /** Whether the table has a number for it. */
    counted: boolean
    right?: Right
  }

const same = (text: string): Words => ({ en: text, 'pt-br': text })

/** Straight quotes as the pairs that open and close: the typeface of the titles draws every straight one as a closing one. */
export const quoted = ({ en, 'pt-br': pt }: Words): Words => ({
  en: en.replace(/"([^"]*)"/g, '“$1”'),
  'pt-br': pt.replace(/"([^"]*)"/g, '“$1”'),
})

/** The id by which a call has its name: some end with a version, which changes without a new call. */
export const keyOf = (id: string): string => id.replace(/ \d\S*$/, '')

/** Every call of a table in its order. What has no words of ours keeps those of the program, in English. */
export const callsIn = ({ today, facts, next }: Table): Call[] =>
  today.states.flatMap(({ state, entries }) =>
    entries.map(({ id, name, category, why, measured, right }) =>
      Object.assign(
        {
          id,
          name: quoted(NAMES[keyOf(id)] ?? same(name)),
          category: category === undefined ? undefined : (CATEGORIES[category] ?? same(category)),
          standing: STATES[state] ?? 'off',
          next: next.includes(id) || undefined,
          counted: measured !== undefined,
          right,
        },
        facts[id],
        WHYS[why] ?? { reason: why, said: same(why) },
      ),
    ),
  )

/** Every call of today. */
export const CALLS: Call[] = callsIn(TABLE)

/** The version that people can install, while the table is of one that is in no commit yet. */
export const INSTALLED = TABLE.commit ? undefined : TABLE.released.replace(/^v/, '')

/** Where everybody can read the table of today, or that of the released version; nowhere while the repository is not public. */
export const TABLE_AT =
  SOURCE.repository && `${SOURCE.repository}/blob/${TABLE.commit ?? TABLE.released}/tables/today.json`
