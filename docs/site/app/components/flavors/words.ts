import type { Length } from '../../../src/data/flavor-lengths.ts'
import type { Kind, Refusal } from '../../../src/data/short-outputs.server.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'

const OF = {
  files: { en: 'data files', 'pt-br': 'arquivos de dados' },
  projects: { en: 'projects', 'pt-br': 'projetos' },
  pages: { en: 'pages', 'pt-br': 'páginas' },
  logs: { en: 'logs', 'pt-br': 'logs' },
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

const KIND: Record<Kind, { en: string; 'pt-br': string }> = {
  search: {
    en: 'all searches together: grep, git grep, rg',
    'pt-br': 'todas as buscas juntas: grep, git grep, rg',
  },
  history: { en: 'git log, also with --stat', 'pt-br': 'git log, também com --stat' },
  paths: { en: 'paths together: git ls-files, grep -l', 'pt-br': 'caminhos juntos: git ls-files, grep -l' },
  joined: { en: 'lines of several commands', 'pt-br': 'linhas com vários comandos' },
}

/** Which answers a row shows, where its command has no test of its own. */
export const kindWords = (language: LanguageId, kind: Kind, command: string): string =>
  kind === 'joined' && command !== 'several commands'
    ? language === 'en'
      ? 'asked only inside lines of several commands, never alone'
      : 'perguntado só em linhas com vários comandos, nunca sozinho'
    : KIND[kind][language]

/** Why some kinds do not reach all their answers. */
export const refusedWords = (language: LanguageId, { project, projects, right, of }: Refusal): string =>
  language === 'en'
    ? `In one of the ${int(language, projects)} projects, ${project}, Claude's safeguards refused the session on both sides from the second message on. Its questions there have no answer and count as wrong on both sides: that is the ${int(language, right)} of ${int(language, of)}.`
    : `Em um dos ${int(language, projects)} projetos, ${project}, as proteções do Claude recusaram a sessão nos dois lados a partir da segunda mensagem. As perguntas dele ali ficaram sem resposta e contam como erradas nos dois lados: por isso ${int(language, right)} de ${int(language, of)}.`
