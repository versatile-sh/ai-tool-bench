/** How much shorter a flavor writes a text, in percent over all texts together, and what was counted. */
export type Length = {
  shorter: number
  counted: 'characters' | 'tokens'
  over: number
  of: 'files' | 'projects' | 'pages'
}

/** The lengths of the table "Our own short forms" in docs/FUNCTIONS.md, held to it and to its sources by a test. */
export const LENGTHS = {
  json: { shorter: 40, counted: 'tokens', over: 17, of: 'files' },
  find: { shorter: 51, counted: 'characters', over: 34, of: 'projects' },
  ls: { shorter: 20, counted: 'characters', over: 34, of: 'projects' },
  'git diff': { shorter: 32, counted: 'characters', over: 34, of: 'projects' },
  'git show': { shorter: 30, counted: 'characters', over: 34, of: 'projects' },
  'git blame': { shorter: 62, counted: 'tokens', over: 11, of: 'projects' },
  'web page': { shorter: 75, counted: 'tokens', over: 44, of: 'pages' },
} as const satisfies Record<string, Length>

export type FlavorId = keyof typeof LENGTHS

export const isFlavor = (id: string): id is FlavorId => Object.hasOwn(LENGTHS, id)

/** The links that all 44 counted pages had, every one of them still in the short form. */
export const PAGE_LINKS = 26_441
