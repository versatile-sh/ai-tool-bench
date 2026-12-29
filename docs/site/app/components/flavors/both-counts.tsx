import { Link } from 'react-router'
import { LENGTHS } from '../../../src/data/flavor-lengths.ts'
import { cutOf } from '../select/gain-words.ts'
import { useLanguage } from '../use-language.ts'
import { LOG_TEST } from './rows.ts'

/** The test of single logs, where four kinds of fact were added after the first result was read. */
const ADDED_LATER = 'flavors-log'

/** Both counts of that test, with and without the facts that came later. */
export function BothCounts({ test }: { test: string }) {
  const { t, language, path } = useLanguage()
  if (test !== ADDED_LATER) return null
  const { cut, still } = LENGTHS['pasted log']
  return (
    <p className="s-amount">
      {cutOf(cut, still)[language]}{' '}
      {t(
        'We added these four kinds after the first result was read, and all of these facts were chosen after the form was made.',
        'Esses quatro tipos entraram depois de ler o primeiro resultado, e todos os fatos foram escolhidos depois de fazer a forma.',
      )}{' '}
      <Link to={path(`/ai/flavors/tests/${LOG_TEST.id}`)}>
        {t(
          'In whole jobs as many answers were right.',
          'Em tarefas inteiras, houve o mesmo número de acertos.',
        )}
      </Link>
    </p>
  )
}
