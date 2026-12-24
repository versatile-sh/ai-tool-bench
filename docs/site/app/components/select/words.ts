import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { installLine } from '../../../src/data/select.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { suites } from '../../../src/suites.ts'
import type { Tone } from '../../kit/index.tsx'
import { ofPrice } from '../best/words.ts'

/** Where a call stands today: it is on, it asks a person first, it lacks the last proof, or it is off. */
export type Standing = 'on' | 'asks' | 'waits' | 'off'

/** How many calls stand where; the four together are `all`. */
export type Counts = Record<Standing | 'all', number>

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

/** What it is, for somebody who never heard of it. */
export const WHAT: Words = {
  en: `${PROGRAM} sits between Claude Code and your tools. Where our tests prove that a tool saves and the work stays right, Claude reads the shorter text of that tool. Everything else runs as always.`,
  'pt-br': `O ${PROGRAM} fica entre o Claude Code e as suas ferramentas. Onde os nossos testes provam que uma ferramenta economiza e o trabalho continua certo, o Claude lê o texto mais curto dela. O resto roda como sempre.`,
}

/** What it does, in one sentence: the same on its page, on the home and for programs. */
export const DOES: Words = {
  en: 'One program that calls each tool only where it wins.',
  'pt-br': 'Um programa que chama cada ferramenta só onde ela ganha.',
}

/** Said wherever one would look for a way to install it. */
export const NOT_PUBLIC: Words = {
  en: 'Not public yet. It opens soon.',
  'pt-br': 'Ainda não é público. Abre em breve.',
}

/** Where one gets it: its address with the line that installs it, or that nobody can have it yet. */
export function whereSaid(language: LanguageId, repository: string): string {
  if (!repository) return NOT_PUBLIC[language]
  const install = `\`${installLine(repository)}\``
  return language === 'en'
    ? `Code: ${repository}. To install it: ${install}.`
    : `Código: ${repository}. Para instalar: ${install}.`
}

/** What a person pastes, by the name of that job in the table: its own name, the words inside a sentence and on the first page. */
export const PASTED: Record<string, Record<'name' | 'inside' | 'one', Words>> = {
  'read a JSON file, pasted': {
    name: { en: 'JSON data', 'pt-br': 'Dados em JSON' },
    inside: { en: 'pasted JSON data', 'pt-br': 'JSON colado' },
    one: { en: 'pasted JSON', 'pt-br': 'JSON colado' },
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

/** The words for many calls and for one, and the look of a call that stands there. */
export const STANDINGS: Record<Standing, { tone: Tone; many: Words; one: Words }> = {
  on: { tone: 'good', many: { en: 'on', 'pt-br': 'ligadas' }, one: { en: 'on', 'pt-br': 'ligada' } },
  asks: {
    tone: 'even',
    many: { en: 'wait for your yes', 'pt-br': 'esperam o seu sim' },
    one: { en: 'waits for your yes', 'pt-br': 'espera o seu sim' },
  },
  waits: {
    tone: 'even',
    many: { en: 'wait for the last proof', 'pt-br': 'esperam a última prova' },
    one: { en: 'waits for the last proof', 'pt-br': 'espera a última prova' },
  },
  off: { tone: 'none', many: { en: 'off', 'pt-br': 'desligadas' }, one: { en: 'off', 'pt-br': 'desligada' } },
}

/** A number of calls with its words, right for one and for many. */
export const countWords = (standing: Standing, count: number): Words =>
  STANDINGS[standing][count === 1 ? 'one' : 'many']

/** What is said today of the calls that are not off. */
export type Said = Exclude<Standing, 'off'>

type Forms = Record<'one' | 'many', Words>

/** What came out for the calls that stand there, and what they wait for. */
const LINES: Record<Said, { what: Forms; waits?: Forms }> = {
  waits: {
    what: {
      one: { en: 'shorter, nothing lost', 'pt-br': 'mais curta, nada se perde' },
      many: { en: 'shorter, nothing lost', 'pt-br': 'mais curtas, nada se perde' },
    },
    waits: STANDINGS.waits,
  },
  asks: {
    what: {
      one: { en: 'cheaper', 'pt-br': 'mais barata' },
      many: { en: 'cheaper', 'pt-br': 'mais baratas' },
    },
    waits: STANDINGS.asks,
  },
  on: {
    what: {
      one: { en: 'on today', 'pt-br': 'ligada hoje' },
      many: { en: 'on today', 'pt-br': 'ligadas hoje' },
    },
  },
}

/** The counts of today in their order: what is on leads as soon as there is any, and a zero stands last. */
export const saidOf = (counts: Counts): Said[] =>
  (counts.on > 0 ? (['on', 'waits', 'asks'] as const) : (['waits', 'asks', 'on'] as const)).filter(
    (standing) => standing === 'on' || counts[standing] > 0,
  )

/** One count as a person reads it: the number with what came out, and what those calls wait for. */
export function lineWords(
  language: LanguageId,
  standing: Said,
  count: number,
): { what: string; waits?: string } {
  const { what, waits } = LINES[standing]
  const form = count === 1 ? 'one' : 'many'
  return { what: `${int(language, count)} ${what[form][language]}`, waits: waits?.[form][language] }
}

/** All counts of today in one line of text. */
export const countsSaid = (language: LanguageId, counts: Counts): string =>
  saidOf(counts)
    .map((standing) => lineWords(language, standing, counts[standing]))
    .map(({ what, waits }) => (waits ? `${what}: ${waits}` : what))
    .join('; ')

/** One count as a short badge. */
export const BADGES: Record<Said, (count: string) => Words> = {
  on: (count) => ({ en: `${count} on`, 'pt-br': `${count} ligadas` }),
  waits: (count) => ({ en: `${count} wait for a last proof`, 'pt-br': `${count} esperam a última prova` }),
  asks: (count) => ({ en: `${count} ask you first`, 'pt-br': `${count} perguntam antes` }),
}

/** What it decides about a call, in a badge: for a row and for the picture. */
export const DECISIONS: Record<Standing, Words> = {
  on: { en: 'On', 'pt-br': 'Ligada' },
  asks: { en: 'Asks you first', 'pt-br': 'Pergunta antes' },
  waits: { en: 'Waits for a proof', 'pt-br': 'Espera a prova' },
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
