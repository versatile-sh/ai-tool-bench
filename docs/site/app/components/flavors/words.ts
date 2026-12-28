import type { Length } from '../../../src/data/flavor-lengths.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'

const OF = {
  files: { en: 'data files', 'pt-br': 'arquivos de dados' },
  projects: { en: 'projects', 'pt-br': 'projetos' },
  pages: { en: 'pages', 'pt-br': 'páginas' },
}

const COUNTED = {
  characters: { en: 'characters', 'pt-br': 'caracteres' },
  tokens: { en: 'tokens', 'pt-br': 'tokens' },
}

/** How much shorter a text gets, and what was counted to say so. */
export const lengthWords = (language: LanguageId, { shorter, counted, over, of }: Length) => ({
  short:
    language === 'en'
      ? `${shorter.toLocaleString(language)}% shorter`
      : `${shorter.toLocaleString(language)}% mais curto`,
  counted: `${COUNTED[counted][language]}, ${int(language, over)} ${OF[of][language]}`,
})
