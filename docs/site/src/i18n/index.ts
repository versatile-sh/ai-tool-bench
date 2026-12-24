import { languages, localize, type LanguageId } from '../languages.ts'
import { portugueseOf } from './portuguese.ts'
import { en, type Copy } from './en.ts'
import { pt } from './pt.ts'

export const copyOf: Record<LanguageId, Copy> = { en, 'pt-br': pt }

/** A sentence that comes from a result file, translated when a translation of that exact sentence exists. */
export function fromData(language: LanguageId, english: string): { text: string; lang?: string } {
  if (language === 'en') return { text: english }
  const translated = portugueseOf(english)
  return translated ? { text: translated } : { text: english, lang: languages[0].tag }
}

export { localize }
