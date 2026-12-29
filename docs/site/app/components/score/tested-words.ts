import type { Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tested } from '../../../src/data/tested.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { capital, limitsOf, share } from './words.ts'

/** How much stands behind a result, in one sentence. A test of texts says that no AI ran. */
export function testedWords(language: LanguageId, { examples, sessions }: Tested, items: Words): string {
  const [many, runs] = [`${int(language, examples)} ${items[language]}`, int(language, sessions)]
  if (language === 'en')
    return sessions > 0
      ? `Tested in ${many}, ${runs} sessions with Claude.`
      : `Tested on ${many}, without an AI.`
  return sessions > 0 ? `Testamos em ${many}, ${runs} sessões com o Claude.` : `Testamos em ${many}, sem IA.`
}

/** Said where only texts were compared and the tool never did a whole job. */
export const NO_WHOLE_JOB: Words = {
  en: 'Whole jobs with Claude: not tested yet.',
  'pt-br': 'Tarefas inteiras com o Claude: ainda sem teste.',
}

/** What the two directions of a change are called. */
export type Ways = Record<'down' | 'up', Words>

export const WAYS_OF: Record<'price' | 'read', Ways> = {
  price: {
    down: { en: 'cheaper', 'pt-br': 'mais barata' },
    up: { en: 'more expensive', 'pt-br': 'mais cara' },
  },
  read: { down: { en: 'shorter', 'pt-br': 'menor' }, up: { en: 'longer', 'pt-br': 'maior' } },
}

const FLAT = 0.05

const flat = (end: number): boolean => Math.abs(end) < FLAT

const NOTHING: Words = { en: 'no change', 'pt-br': 'nenhuma mudança' }

/** Both ends of a range in plain words, the end nearer to no change first where both lie on one side. */
export function spanWords(language: LanguageId, ways: Ways, [low, high]: [number, number]): string {
  const [from, to] = language === 'en' ? ['from ', ' to '] : ['de ', ' a ']
  const way = (end: number): string => ways[end < 0 ? 'down' : 'up'][language]
  const said = (end: number): string =>
    flat(end) ? NOTHING[language] : `${share(language, end)} ${way(end)}`
  if (flat(low) && flat(high)) return NOTHING[language]
  const [near, far] = Math.abs(low) <= Math.abs(high) ? [low, high] : [high, low]
  if (flat(near)) return `${from}${NOTHING[language]}${to}${said(far)}`
  if (low < 0 !== high < 0) return `${from}${said(low)}${to}${said(high)}`
  return `${language === 'en' ? '' : from}${share(language, near)}${to}${said(far)}`
}

/** Where the change of a typical job or text probably lies; nothing where there are too few for a range. */
export const rangeWords = (
  language: LanguageId,
  main: 'price' | 'read',
  noun: Words,
  interval: [number, number] | undefined,
): string | undefined => interval && `${noun[language]}: ${spanWords(language, WAYS_OF[main], interval)}.`

/**
 * A typical example in one line: what is ruled out where both ends are near to no change, and otherwise the range
 * with the one end that rules something out.
 */
export function typicalWords(language: LanguageId, answer: Answer, noun: Words): string | undefined {
  const limits = limitsOf(language, answer)
  if (limits.length === 2) return `${noun[language]}: ${limits.join(', ')}.`
  const range = rangeWords(language, answer.main, noun, answer.interval)
  return limits[0] ? `${range} ${capital(limits[0])}.` : range
}
