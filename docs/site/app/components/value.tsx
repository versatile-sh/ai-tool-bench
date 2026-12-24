import type { Duel } from '../../src/data/duel.ts'
import { useLanguage } from './use-language.ts'

type Props = { duel: Duel; index: 0 | 1 }

/** One of two values read together. The better one has more weight and a check mark, not only a colour. */
export function Value({ duel, index }: Props) {
  const { t } = useLanguage()
  const mark = duel.marks[index]
  return (
    <span className="value" data-mark={mark} data-chance={duel.chance || duel.small || undefined}>
      {duel.texts[index]}
      {mark === 'better' && (
        <svg role="img" aria-label={t('Better', 'Melhor')} viewBox="0 0 16 16">
          <path d="m2 8 4 4 8-9" fill="none" stroke="currentColor" strokeWidth="2.1" />
        </svg>
      )}
    </span>
  )
}

/** How far the worse value is from the better one, and whether that may be chance; once when both are equal. */
export function Gap({ duel, index }: Props) {
  const { t } = useLanguage()
  const mark = duel.marks[index]
  if (mark === 'better' || (mark === 'equal' && index === 0)) return null
  return (
    <span className="gap" data-chance={duel.chance || duel.small || undefined}>
      <b data-mark={mark}>{duel.note}</b>
      {duel.chance && (
        <i>{duel.unasked ? t('no verdict', 'sem veredito') : t('may be chance', 'pode ser acaso')}</i>
      )}
    </span>
  )
}

/** A value as a length: its share of 100, or of the larger of the two. */
export function Meter({ part }: { part: number }) {
  return (
    <span className="meter" aria-hidden="true">
      <i style={{ width: `${Math.min(100, Math.max(0, part))}%` }} />
    </span>
  )
}
