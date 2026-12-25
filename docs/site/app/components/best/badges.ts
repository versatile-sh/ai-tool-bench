import { COST, type Choice } from '../../../src/data/choices.ts'
import { isSlight } from '../../../src/data/duel.ts'
import type { Words } from '../../../src/data/status.ts'
import { WITH_CATCH, type Tone } from '../../../src/data/tone.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { lossWords } from '../score/words.ts'
import type { Row } from './data.server.ts'
import { savedWords } from './words.ts'

const SAME: Words = { en: 'no difference', 'pt-br': 'sem diferença' }
const UNCLEAR: Words = { en: 'no clear difference', 'pt-br': 'sem diferença clara' }
const WORSE: Words = { en: 'the work gets worse', 'pt-br': 'o trabalho piora' }

export type Badge = { tone: Tone; text: string }

type Judged = { choice: Pick<Choice, 'metric' | 'named'>; change?: number }

/** The change that decided, and what it is of: the price of whole jobs where a named loss was weighed against it. */
export const decidedBy = ({ choice, change }: Judged): { change?: number; metric: string } =>
  choice.named ? { change: choice.named.change, metric: COST } : { change, metric: choice.metric ?? '' }

/** What came out of a choice in one badge, and a yellow one beside a saving with a catch. */
export function badgesOf(language: LanguageId, row: Judged & Pick<Row, 'facts' | 'toned' | 'word'>): Badge[] {
  const { choice, facts, toned, word } = row
  const { tone } = toned
  const { change, metric } = decidedBy(row)
  if (change === undefined) return [{ tone, text: word[language] }]
  if (tone === 'even' && !choice.named) return [{ tone, text: (isSlight(change) ? SAME : UNCLEAR)[language] }]
  if (tone === 'bad' && change < 0) {
    const [gone, kept] = facts ? [1 - facts.kept / facts.of, facts.of] : [0, 0]
    const said = kept > 0 && gone > 0 ? lossWords(language, gone, '').short : WORSE[language]
    return [{ tone, text: said.trim() }]
  }
  const first = { tone, text: savedWords(language, metric, change) }
  return toned.catch || choice.named ? [first, { tone: 'even', text: WITH_CATCH[language] }] : [first]
}
