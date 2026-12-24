import { int } from '../format.ts'
import { localize, type LanguageId } from '../languages.ts'
import { markdownPath } from './address.ts'
import { full } from './origin.ts'

/** A language with what a text in it needs: the wording, a part of a whole, and a page as Markdown. */
export type Reader = {
  language: LanguageId
  say: (en: string, pt: string) => string
  of: (some: number, all: number) => string
  page: (path: string) => string
}

export function readerOf(language: LanguageId): Reader {
  const say: Reader['say'] = (en, pt) => (language === 'en' ? en : pt)
  return {
    language,
    say,
    of: (some, all) => `${int(language, some)} ${say('of', 'de')} ${int(language, all)}`,
    page: (path) => full(markdownPath(localize(language, path))),
  }
}
