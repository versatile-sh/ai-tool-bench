import { Link } from 'react-router'
import type { Filled, MeasureId } from '../../../src/data/scorecard.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { styleOf } from '../../kit/figures.tsx'
import { Bold } from '../../kit/marks.tsx'
import { toolName } from '../../kit/tools.tsx'
import { valueOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Tool } from './data.server.ts'

/** Price, right answers and waiting time of one job without and with a tool, as far as its test recorded them. */
export function factsOf(language: LanguageId, rows: Filled[]) {
  const read = (id: MeasureId): [without: string, own: string] | undefined => {
    const row = rows.find((one) => one.id === id)
    return row && [valueOf(language, id, row.sides[0]), valueOf(language, id, row.sides[1])]
  }
  return { price: read('price'), right: read('right'), time: read('wait') }
}

/** The same three facts of the tool's own job in one line, for a row of the narrow ruler. */
export function briefOf(language: LanguageId, rows: Filled[]): string {
  const { price, right, time } = factsOf(language, rows)
  const word = language === 'en' ? 'right' : 'certas'
  return [price?.[1], right && `${right[1]} ${word}`, time?.[1]].filter(Boolean).join(' · ')
}

/** What one wants to know about the chosen tool, under its point; the height is the same with and without. */
export function Reading({ picked, tool, at }: { picked?: string; tool?: Tool; at: number }) {
  const { language, t, path } = useLanguage()
  if (!picked)
    return (
      <p className="lp-hint">
        {t(
          'Point at a tool or tap it for its numbers.',
          'Aponte ou toque numa ferramenta para ver os números.',
        )}
      </p>
    )
  const { price, right, time } = factsOf(language, tool?.rows ?? [])
  const name = toolName(picked)
  return (
    <div className="lp-read" style={styleOf({ '--at': `${at}%` })} data-ranked={tool ? '' : undefined}>
      {price ? (
        <p>
          <Bold>
            {t(`${price[1]} a job, ${price[0]} without it`, `${price[1]} por tarefa, ${price[0]} sem ela`)}
          </Bold>
        </p>
      ) : (
        <p>{t('No price of a whole job yet.', 'Ainda sem o preço de uma tarefa inteira.')}</p>
      )}
      <p>
        {right && (
          <Bold>
            {[
              t(`${right[1]} right`, `${right[1]} certas`),
              time && t(`${time[1]} of waiting`, `${time[1]} de espera`),
            ]
              .filter(Boolean)
              .join(', ')}
          </Bold>
        )}
        <Link to={path(`/ai/${picked}`)}>{t(`See ${name}`, `Ver ${name}`)} →</Link>
      </p>
    </div>
  )
}
