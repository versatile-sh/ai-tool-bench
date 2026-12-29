/** How much shorter a flavor writes a text, in percent over all texts together, and what was counted. */
export type Length = {
  shorter: number
  counted: 'characters' | 'tokens'
  over: number
  of: 'files' | 'projects' | 'pages' | 'logs'
  /** What a program still found in the short form, out of all that the plain text had. */
  still: {
    there: number
    of: number
    what: 'values' | 'paths' | 'names' | 'changed lines' | 'lines' | 'links' | 'facts'
  }
  /** What the same count did not find again, out of everything else that it looked for. */
  gone?: { lost: number; of: number }
  /** What the form cuts in the middle, out of all texts of that kind. They are part of `still`. */
  cut?: Record<CutKind, { lost: number; of: number }>
  /** Set where one count ran this form and rtk on the same outputs, before any test with Claude. */
  exam?: Exam
}

/** The kinds of text that a form can cut in the middle. */
export type CutKind = 'times' | 'pairs' | 'paths' | 'addresses'

/** What the exam of search, history, paths and joined lines holds beside the length of our form. */
export type Exam = {
  /** The id in our own program by which a person switches the form. */
  way: string
  /** How much shorter rtk wrote the same outputs, over all tokens, and what of them its text no longer has. */
  rtk: { shorter: number; lost: number; of: number }
}

/** The day of that exam, and the projects whose outputs it read. */
export const EXAM = { day: '2026-12-28', projects: 27 }

/** `git log --stat` in the same exam, which has no row of its own. */
export const LOG_STAT = { shorter: 8.1, facts: 1408 }

const examined = (way: string, shorter: number, facts: number, [rtkShorter, rtkLost]: [number, number]) =>
  ({
    shorter,
    counted: 'tokens',
    over: EXAM.projects,
    of: 'projects',
    still: { there: facts, of: facts, what: 'facts' },
    exam: { way, rtk: { shorter: rtkShorter, lost: rtkLost, of: facts } },
  }) satisfies Length

/** Both tables of "Our own short forms" in docs/FUNCTIONS.md, held to it and to its sources by a test. */
export const LENGTHS = {
  json: {
    shorter: 40,
    counted: 'tokens',
    over: 17,
    of: 'files',
    still: { there: 2912, of: 2912, what: 'values' },
  },
  'pasted log': {
    shorter: 32.4,
    counted: 'tokens',
    over: 24,
    of: 'logs',
    still: { there: 8263, of: 10147, what: 'facts' },
    cut: {
      times: { lost: 1417, of: 1998 },
      pairs: { lost: 387, of: 1013 },
      paths: { lost: 66, of: 244 },
      addresses: { lost: 14, of: 129 },
    },
  },
  find: {
    shorter: 51,
    counted: 'characters',
    over: 34,
    of: 'projects',
    still: { there: 103_900, of: 103_900, what: 'paths' },
  },
  ls: {
    shorter: 20,
    counted: 'characters',
    over: 34,
    of: 'projects',
    still: { there: 4605, of: 4605, what: 'names' },
  },
  'git diff': {
    shorter: 32,
    counted: 'characters',
    over: 34,
    of: 'projects',
    still: { there: 6167, of: 6167, what: 'changed lines' },
  },
  'git show': {
    shorter: 30,
    counted: 'characters',
    over: 34,
    of: 'projects',
    still: { there: 6167, of: 6167, what: 'changed lines' },
  },
  'git blame': {
    shorter: 62,
    counted: 'tokens',
    over: 11,
    of: 'projects',
    still: { there: 2745, of: 2745, what: 'lines' },
  },
  'web page': {
    shorter: 75,
    counted: 'tokens',
    over: 44,
    of: 'pages',
    still: { there: 26_441, of: 26_441, what: 'links' },
    gone: { lost: 9, of: 527_954 },
  },
  grep: examined('search.grep', 19.5, 2829, [10, 300]),
  'git grep': examined('search.git-grep', 23.3, 2945, [0, 0]),
  rg: examined('search.rg', 21.3, 1473, [3.4, 55]),
  'git log': examined('history.log', 11.3, 1821, [66.9, 558]),
  'git ls-files': examined('paths.ls-files', 48.7, 5114, [0, 0]),
  'grep -l': examined('joined.lines', 39.5, 2048, [4.1, 0]),
  'git status --short': examined('status.status', 38.2, 384, [0, 0]),
  'wc -l': examined('counts.wc', 17.1, 849, [18.3, 3]),
  'several commands': examined('joined.lines', 13.4, 5688, [18.6, 771]),
} as const satisfies Record<string, Length>

export type FlavorId = keyof typeof LENGTHS

export const isFlavor = (id: string): id is FlavorId => Object.hasOwn(LENGTHS, id)

/** The links that all 44 counted pages had, every one of them still in the short form. */
export const PAGE_LINKS: number = LENGTHS['web page'].still.there
