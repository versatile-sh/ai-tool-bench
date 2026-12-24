import { useLocation } from 'react-router'
import { copyOf } from '../../src/i18n/index.ts'
import { languageOf, pathIn } from '../../src/languages.ts'

/** The language of the page, its words and a way to write addresses in it. */
export function useLanguage() {
  const { pathname } = useLocation()
  const language = languageOf(pathname)
  return {
    language: language.id,
    t: (en: string, pt: string) => (language.id === 'en' ? en : pt),
    tag: language.tag,
    copy: copyOf[language.id],
    path: (plain: string) => pathIn(language, plain),
    pathname,
  }
}
