import type { Answer } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tested as Amount } from '../../../src/data/tested.ts'
import { TYPICAL } from '../../../src/i18n/asked.ts'
import { Bold } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { NO_WHOLE_JOB, rangeWords, testedWords } from './tested-words.ts'

type Behind = { answer?: Answer; task?: { items: Words }; tested?: Amount; unused?: Words }

/** Beside every result: how much was tested, where a typical example probably lies, and what was not tested. */
export function Tested({ score: { answer, task, tested, unused } }: { score: Behind }) {
  const { language } = useLanguage()
  if (!task || !tested) return null
  const noun = TYPICAL[task.items.en]
  const range = answer && noun && !unused && rangeWords(language, answer.main, noun, answer.interval)
  return (
    <span className="s-tested">
      <span>
        <Bold>{testedWords(language, tested, task.items)}</Bold>
      </span>{' '}
      {range && (
        <span>
          <Bold>{range}</Bold>
        </span>
      )}{' '}
      {answer?.textOnly && <span>{NO_WHOLE_JOB[language]}</span>}
    </span>
  )
}
