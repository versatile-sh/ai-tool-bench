import { lossOf } from '../../../src/data/loss.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import { recordedWords, type FirstPart } from '../../../src/data/first-part.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { lossWords } from './words.ts'

/** A short note under a headline that changes how to read it; `id` names the line of the details that says it. */
export type Chip = { id: 'worst' | 'answer' | 'use' | 'jobs'; tone: 'bad' | 'even'; text: string }

export type Noted = {
  answer?: Answer
  /** How many jobs have fewer right answers with the tool. */
  jobsWorse: number
  /** In how many sessions the tool was used, where that was under half of them. */
  seen?: [used: number, of: number]
  first?: FirstPart
  /** What a test of single steps looks for, in the plural. */
  kept?: string
}

/** No more than two of them stand under a headline. */
const MOST = 2

/** The chips of a test, the one that weighs most first. */
export function chipsOf(language: LanguageId, { answer, jobsWorse, seen, first, kept }: Noted): Chip[] {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const lost = answer?.main === 'read' && answer.lost && answer.loss !== undefined ? answer.loss : 0
  const chips: (Chip | false)[] = [
    jobsWorse > 0 && {
      id: 'worst',
      tone: 'bad',
      text:
        jobsWorse === 1
          ? t('1 job worse', '1 tarefa pior')
          : t(`${int(language, jobsWorse)} jobs worse`, `${int(language, jobsWorse)} tarefas piores`),
    },
    lost > 0 &&
      lossOf(lost).size !== 'none' && {
        id: 'answer',
        tone: lossWords(language, lost, '').mild ? 'even' : 'bad',
        text: lossWords(language, lost, kept ?? t('facts', 'fatos')).said,
      },
    seen !== undefined && {
      id: 'use',
      tone: 'even',
      text: t(
        `used in ${int(language, seen[0])} of ${int(language, seen[1])}`,
        `usado em ${int(language, seen[0])} de ${int(language, seen[1])}`,
      ),
    },
    first !== undefined && { id: 'jobs', tone: 'even', text: recordedWords(language, first) },
  ]
  return chips.filter((chip) => chip !== false).slice(0, MOST)
}
