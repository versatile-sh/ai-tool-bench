import type { LanguageId } from '../languages.ts'

/** How far a recording is while it is only a first part: the pairs it has, of the pairs it will have. */
export type FirstPart = { pairs: number; of: number }

const SAID = /^first part, (\d+) of (\d+) pairs$/

/** Reads the mark from the `provisional` line of a case; any other line is not a first part. */
export function firstPartOf(provisional: string | undefined): FirstPart | undefined {
  const [, pairs, of] = SAID.exec(provisional ?? '') ?? []
  return pairs && of ? { pairs: Number(pairs), of: Number(of) } : undefined
}

/** Said beside an answer that a first part does not decide yet: when it will be. */
export const decisionWords = (language: LanguageId, { pairs, of }: FirstPart): string =>
  language === 'en'
    ? `we decide at ${of} pairs, ${pairs} so far`
    : `decidimos com ${of} pares, já temos ${pairs}`

/** How much of a recording stands, where a row says that nothing is clear yet. */
export const recordedWords = (language: LanguageId, { pairs, of }: FirstPart): string =>
  language === 'en' ? `${pairs} of ${of} pairs recorded` : `${pairs} de ${of} pares gravados`

/** The mark as a reader sees it beside a verdict. */
export const firstPartWords = (language: LanguageId, { pairs, of }: FirstPart): string =>
  language === 'en' ? `first part, ${pairs} of ${of} pairs` : `primeira parte, ${pairs} de ${of} pares`
