import { Mark } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { lineWords, saidOf, STANDINGS, type Counts } from './words.ts'
import './parts.css'

/** What came out for the calls and what they wait for, one line for each count; `near` fills the ring of those that wait. */
export function TodayCounts({ counts, near }: { counts: Counts; near?: number }) {
  const { t, language } = useLanguage()
  return (
    <ul className="sel-counts" aria-label={t('Today', 'Hoje')}>
      {saidOf(counts).map((standing) => {
        const { what, waits } = lineWords(language, standing, counts[standing])
        const tone = counts[standing] === 0 ? 'none' : STANDINGS[standing].tone
        return (
          <li key={standing} data-tone={tone}>
            <Mark is={tone} share={near === undefined ? undefined : { part: near }} />
            <span>
              {tone === 'none' ? what : <b>{what}</b>}
              {waits && `: ${waits}`}
            </span>
          </li>
        )
      })}
    </ul>
  )
}
