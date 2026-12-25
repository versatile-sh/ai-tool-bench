import type { ReactNode } from 'react'
import { amounts } from '../../../src/data/duel.ts'
import { typicalWords } from '../../../src/data/typical.ts'
import { decimal } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { vars } from '../../kit/vars.ts'
import type { Reading } from '../results/list.server.ts'
import { useLanguage } from '../use-language.ts'
import { OURS, RIVAL, TYPICAL_REPOSITORY } from './words.ts'

const NAMES = [RIVAL, OURS]
const WHOLE = 10

/** How many times the larger value holds the smaller one, such as 7.5×. */
export function timesOf(language: LanguageId, values: [number, number]): string {
  const times = Math.max(...values) / Math.min(...values)
  return `${decimal(language, times, times >= WHOLE ? 0 : 1)}×`
}

type Said = { win: string; lose: string }

/** Two amounts of the same work, as two lines on one scale, and how many times the larger one is the smaller one. */
export function Pair({
  title,
  reading,
  said,
  children,
}: {
  title: string
  reading: Reading
  said: Said
  children?: ReactNode
}) {
  const { t, language } = useLanguage()
  const { values, metric, verdict } = reading
  const texts = amounts(language, metric, values)
  const longest = Math.max(...values)
  const clear = verdict === 'improves' || verdict === 'worsens'
  const won = values[1] < values[0]
  return (
    <div className="vxc-pair">
      <h2>{title}</h2>
      <p className="vxc-factor" data-tone={clear ? (won ? 'good' : 'bad') : 'even'}>
        {clear ? (
          <>
            <b>{timesOf(language, values)}</b> {won ? said.win : said.lose}
          </>
        ) : (
          t('No proven difference', 'Sem diferença comprovada')
        )}
      </p>
      <p className="s-typical">{typicalWords(language, TYPICAL_REPOSITORY, reading)}</p>
      <dl>
        {values.map((value, index) => (
          <div
            key={NAMES[index]}
            data-ours={index === 1 || undefined}
            data-tone={index === 1 && clear ? (won ? 'good' : 'bad') : undefined}
            style={vars({ '--part': value / longest })}
          >
            <dt>{NAMES[index]}</dt>
            <dd>
              <i aria-hidden="true">
                <s />
              </i>
              <b>{texts[index]}</b>
            </dd>
          </div>
        ))}
      </dl>
      {children}
    </div>
  )
}
