import type { Filled, MeasureId } from '../../../src/data/scorecard.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { valueOf, whyOf } from '../score/words.ts'
import type { Tool } from './data.server.ts'

/** Price and right answers of one job without and with a tool, as far as its test recorded them. */
function factsOf(language: LanguageId, rows: Filled[]) {
  const read = (id: MeasureId): [without: string, own: string] | undefined => {
    const row = rows.find((one) => one.id === id)
    return row && [valueOf(language, id, row.sides[0]), valueOf(language, id, row.sides[1])]
  }
  return { price: read('price'), right: read('right') }
}

/** The same two facts of the tool's own job in one line, for its row on the first page. */
export function briefOf(language: LanguageId, rows: Filled[]): string {
  const { price, right } = factsOf(language, rows)
  const word = language === 'en' ? 'right' : 'certas'
  return [price?.[1], right && `${right[1]} ${word}`].filter(Boolean).join(' · ')
}

/** Why the price of a tool has another colour than the number alone would have, with the right answers where both sides did equally many jobs. */
export function reasonOf(
  language: LanguageId,
  { answer, rows }: Pick<Tool, 'answer' | 'rows'>,
): string | undefined {
  const [without, own] = rows.find(({ id }) => id === 'right')?.sides ?? []
  const alike = without && own && without.of === own.of
  return whyOf(language, answer, alike ? { without: without.value, own: own.value } : undefined)
}
