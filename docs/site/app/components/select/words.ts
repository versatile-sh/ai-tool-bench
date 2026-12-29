import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { installLine, type Source, type Standing } from '../../../src/data/select.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { suites } from '../../../src/suites.ts'
import type { Tone } from '../../kit/index.tsx'
import { ofPrice } from '../best/words.ts'

/** Where a call can stand, in the order of every list and of every count. */
export const ORDER: Standing[] = ['on', 'asks', 'waits', 'off']

/** How many calls stand where; the four together are `all`. */
export type Counts = Record<Standing | 'all', number> & {
  /** How many of those that are on are so only from the next version on. */
  next?: number
}

/** The name of our own program for a page, the same in every language. */
export const NAME: Words = { en: PROGRAM, 'pt-br': PROGRAM }

/** The parts of its page, in their order; the first one stands at the address of the page itself. */
export const PARTS = ['how', 'calls', 'install', 'questions'] as const

export type PartId = (typeof PARTS)[number]

/** Where the card with the parts stands on its page. */
export const CARD = 'parts'

/** The address of one part of its page. */
export const partPath = (part: PartId): string =>
  part === PARTS[0] ? PROGRAM_PAGE : `${PROGRAM_PAGE}/${part}`

/** Older places on its page, which links from elsewhere may still name. */
export const PLACES_BEFORE: Partial<Record<string, PartId>> = { today: 'calls', install: 'install' }

/** All that its first screen says: what it promises in a few words, and where it stands. */
export const CLAIM: Words = { en: 'Tools, only where they win.', 'pt-br': 'Cada ferramenta, só onde ganha.' }
export const BETWEEN: Words = {
  en: 'It sits between Claude Code and your tools.',
  'pt-br': 'Fica entre o Claude Code e as suas ferramentas.',
}

/** What it is, for somebody who never heard of it and wants all of it. */
export const WHAT: Words = {
  en: `${PROGRAM} sits between Claude Code and your tools. Where our tests prove that a tool saves and the work stays right, Claude reads the shorter text of that tool. Everything else runs as always.`,
  'pt-br': `O ${PROGRAM} fica entre o Claude Code e as suas ferramentas. Onde os nossos testes provam que uma ferramenta economiza e o trabalho continua certo, o Claude lê o texto mais curto dela. O resto roda como sempre.`,
}

/** What it does, in one sentence: the same on its page, on the home and for programs. */
export const DOES: Words = {
  en: 'One program that calls each tool only where it wins.',
  'pt-br': 'Um programa que chama cada ferramenta só onde ela ganha.',
}

/** Said wherever one would look for a way to install it, as long as nobody else can read its code. */
export const NOT_PUBLIC: Words = {
  en: 'Not public yet. It opens soon.',
  'pt-br': 'Ainda não é público. Abre em breve.',
}

/** Said where the install line will stand, from the day on which the code is public to the first release. */
export const NOT_RELEASED: Record<'soon' | 'today', Words> = {
  soon: {
    en: 'The first version to install comes soon.',
    'pt-br': 'A primeira versão para instalar sai em breve.',
  },
  today: {
    en: 'Today you can build it: Docker and `./build.sh`.',
    'pt-br': 'Hoje dá para compilar: Docker e `./build.sh`.',
  },
}

/** What the button to its code says. */
export const CODE: Words = { en: 'Code on GitHub', 'pt-br': 'Código no GitHub' }

/** Where one gets it: its address with the line that installs it, how one builds it, or that nobody can have it yet. */
export function whereSaid(language: LanguageId, { repository, released }: Source): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  if (!repository) return NOT_PUBLIC[language]
  const install = released
    ? `${t('To install it', 'Para instalar')}: \`${installLine(repository)}\`.`
    : `${NOT_RELEASED.soon[language]} ${NOT_RELEASED.today[language]}`
  return `${t('Code', 'Código')}: ${repository}. ${install}`
}

/** What a person pastes, by the name of that job in the table: its own name, the words inside a sentence and on the first page. */
export const PASTED: Record<string, Record<'name' | 'inside' | 'one', Words>> = {
  'read a JSON file, pasted': {
    name: { en: 'JSON data', 'pt-br': 'Dados em JSON' },
    inside: { en: 'pasted JSON data', 'pt-br': 'JSON colado' },
    one: { en: 'pasted JSON', 'pt-br': 'JSON colado' },
  },
  'read a log, pasted': {
    name: { en: 'Log', 'pt-br': 'Log' },
    inside: { en: 'pasted logs', 'pt-br': 'logs colados' },
    one: { en: 'pasted log', 'pt-br': 'log colado' },
  },
  'read a web page, pasted': {
    name: { en: 'Web page', 'pt-br': 'Página web' },
    inside: { en: 'pasted web pages', 'pt-br': 'páginas web coladas' },
    one: { en: 'pasted web page', 'pt-br': 'página web colada' },
  },
  'read a JavaScript file, pasted': {
    name: { en: 'JavaScript code', 'pt-br': 'Código JavaScript' },
    inside: { en: 'pasted JavaScript code', 'pt-br': 'código JavaScript colado' },
    one: { en: 'pasted JavaScript', 'pt-br': 'JavaScript colado' },
  },
}

/** What happens to every other command. */
export const ELSE: Words = {
  en: 'Every other command runs as it is.',
  'pt-br': 'Os outros comandos rodam como sempre.',
}

/** The bench itself, for who has a tool of their own: the same words on the home and for programs. */
export const OWN_TEST: Record<'name' | 'how' | 'same', Words> = {
  name: { en: 'Test your own tool.', 'pt-br': 'Teste a sua ferramenta.' },
  how: {
    en: 'One text file describes the test, and your coding agent can write it for you.',
    'pt-br': 'Um arquivo de texto descreve o teste, e o seu agente de código escreve esse arquivo para você.',
  },
  same: {
    en: 'Without an AI in the test, the result is the same on every computer.',
    'pt-br': 'Sem uma IA no teste, o resultado é igual em qualquer computador.',
  },
}

const [suite] = suites

/** Where the bench explains how one tests a tool of one's own, and how one repeats our tests. */
export const OWN_TEST_AT = `${suite?.repository}#test-your-own-tool`
export const REPEAT_AT = `${suite?.repository}#run-it`

/** What stands after a number of calls, for one and for many, and their colour. */
export const COUNTED: Record<Standing, { tone: Tone; one: Words; many: Words }> = {
  on: { tone: 'good', one: { en: 'on', 'pt-br': 'ligada' }, many: { en: 'on', 'pt-br': 'ligadas' } },
  asks: {
    tone: 'even',
    one: { en: 'asks you first', 'pt-br': 'pergunta antes' },
    many: { en: 'ask you first', 'pt-br': 'perguntam antes' },
  },
  waits: {
    tone: 'even',
    one: { en: 'not on yet', 'pt-br': 'ainda não ligada' },
    many: { en: 'not on yet', 'pt-br': 'ainda não ligadas' },
  },
  off: { tone: 'none', one: { en: 'off', 'pt-br': 'desligada' }, many: { en: 'off', 'pt-br': 'desligadas' } },
}

/** The words after a number of calls, right for one and for many. */
export const countWords = (standing: Standing, count: number): Words =>
  COUNTED[standing][count === 1 ? 'one' : 'many']

/** A number of calls with where they stand. */
export const countSaid = (language: LanguageId, standing: Standing, count: number): string =>
  `${int(language, count)} ${countWords(standing, count)[language]}`

/** What the counts of today name: what is on, also when that is nothing, and everything else that there is. */
export const saidOf = (counts: Counts): Standing[] =>
  ORDER.filter((standing) => standing === 'on' || counts[standing] > 0)

/** How many of the calls that are on people get only with the next version. */
export const nextSaid = (language: LanguageId, count: number): string =>
  `${int(language, count)} ${NEXT[language]}`

/** All counts of today in one line of text. */
export const countsSaid = (language: LanguageId, counts: Counts): string =>
  saidOf(counts)
    .map((standing) => {
      const said = countSaid(language, standing, counts[standing])
      return standing === 'on' && counts.next ? `${said} (${nextSaid(language, counts.next)})` : said
    })
    .join(', ')

/** Where a call stands that is not off. */
export type Said = Exclude<Standing, 'off'>

/** How many whole jobs were right with a call and without it; the two never stand alone. */
export function rightWords(
  language: LanguageId,
  { with: own, without, of }: Record<'with' | 'without' | 'of', number>,
): string {
  const [some, others, all] = [own, without, of].map((count) => int(language, count))
  return language === 'en'
    ? `Whole jobs that came out right: ${some} of ${all} with it, ${others} of ${all} without it.`
    : `Tarefas inteiras certas: ${some} de ${all} com, ${others} de ${all} sem.`
}

/** Said beside a call that a newer test turned on, while the released program does not have it yet. */
export const NEXT: Words = { en: 'from the next version on', 'pt-br': 'a partir da próxima versão' }

/** Said where fewer jobs were right with a call that is on or asks: the rule lets it pass only while no loss is proven. */
export const MAYBE_LUCK: Words = {
  en: 'So small a difference may be luck.',
  'pt-br': 'Uma diferença tão pequena pode ser acaso.',
}

/** What it decides about a call, in a badge: for a row and for the picture. */
export const DECISIONS: Record<Standing, Words> = {
  on: { en: 'On', 'pt-br': 'Ligada' },
  asks: { en: 'Asks you first', 'pt-br': 'Pergunta antes' },
  waits: { en: 'Not on yet', 'pt-br': 'Ainda não ligada' },
  off: { en: 'Off', 'pt-br': 'Desligada' },
}

/** The colour of a decision: what is off is red where the work gets worse, and yellow where it only does not help. */
export function toneFor(standing: Standing, result: Tone): Tone {
  if (standing === 'on') return 'good'
  if (standing !== 'off') return 'even'
  return result === 'good' ? 'even' : result
}

/** The most that everything without a loss can save, so that nobody expects more. */
export const mostWords = (language: LanguageId, most: number): string =>
  language === 'en'
    ? `All shorter ways without a loss take at most ${ofPrice(language, most)} off the price of a usual job.`
    : `Todas as formas mais curtas sem perda tiram no máximo ${ofPrice(language, most)} do preço de uma tarefa comum.`
