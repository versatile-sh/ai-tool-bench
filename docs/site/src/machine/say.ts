import type { Words } from '../data/status.ts'
import type { LanguageId } from '../languages.ts'

/** One sentence in every language of the site. */
export const both = (say: (language: LanguageId) => string): Words => ({
  en: say('en'),
  'pt-br': say('pt-br'),
})

/** What stands in the place of a value that nobody measured: the reason, never an empty place. */
export type Absent = { not_measured: Words }

export const absent = (en: string, pt: string): Absent => ({ not_measured: { en, 'pt-br': pt } })

export const isAbsent = (value: unknown): value is Absent =>
  typeof value === 'object' && value !== null && 'not_measured' in value
