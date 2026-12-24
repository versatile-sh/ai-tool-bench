import { percent } from '../format.ts'
import type { LanguageId } from '../languages.ts'
import type { Words } from './status.ts'

/** The change of the typical example, each family counted once, and where it probably lies. */
export type Typical = { typical?: number; interval?: [number, number] }

/** The line under a headline: the typical change and its range, or why there is none. */
export function typicalWords(language: LanguageId, noun: Words, { typical, interval }: Typical): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const said = noun[language]
  if (typical === undefined)
    return t(
      `${said}: no number, too few examples or mostly zero.`,
      `${said}: sem número, poucos exemplos ou quase todos zero.`,
    )
  const change = percent(language, typical)
  if (!interval)
    return t(
      `${said}: ${change}, too few examples for a range.`,
      `${said}: ${change}, poucos exemplos para uma faixa.`,
    )
  const [low, high] = interval.map((end) => percent(language, end))
  return t(
    `${said}: ${change}, somewhere between ${low} and ${high}`,
    `${said}: ${change}, algo entre ${low} e ${high}`,
  )
}

/** The same in a few words, for the sentence of a line in a list. */
export function typicalShort(language: LanguageId, noun: Words, { typical, interval }: Typical): string {
  if (typical === undefined) return ''
  const range = interval?.map((end) => percent(language, end)).join(language === 'en' ? ' to ' : ' a ')
  const said = noun[language].charAt(0).toLowerCase() + noun[language].slice(1)
  return `${said}: ${percent(language, typical)}${range ? ` (${range})` : ''}`
}
