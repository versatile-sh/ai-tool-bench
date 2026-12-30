import type { Proof } from '../../../src/data/proofs.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { isFilled, type Filled, type Row } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import { int, percent } from '../../../src/format.ts'
import { State } from '../../figures/state.tsx'
import { useLanguage } from '../use-language.ts'
import { judgementOf, valueOf } from './words.ts'

type Averaged = {
  rows: Row[]
  proofs: Proof[]
  /** What the rows are, in the words that follow their number. */
  kind: string
  lost: boolean
}

const filled = (rows: Row[], id: Row['id']): Filled | undefined => {
  const row = rows.find((one) => one.id === id)
  return row && isFilled(row) ? row : undefined
}

function Lost({ row }: { row?: Filled }) {
  const { t, language } = useLanguage()
  const { value = 0, of = 0 } = row?.sides[1] ?? {}
  if (!row || of === 0) return <span data-cell="lost" />
  const gone = of - value
  return (
    <span data-cell="lost">
      {gone > 0 ? (
        <State is="bad">
          <i>{t('lost ', 'perdeu ')}</i>
          {t(
            `${int(language, gone)} of ${int(language, of)}`,
            `${int(language, gone)} de ${int(language, of)}`,
          )}
        </State>
      ) : (
        <State is="good">
          {t('nothing', 'nada')}
          <i>{t(' lost', ' perdido')}</i>
        </State>
      )}
    </span>
  )
}

function Read({ rows, lost }: Pick<Averaged, 'rows' | 'lost'>) {
  const { t, language } = useLanguage()
  const row = filled(rows, 'read')
  if (!row) return null
  const [without, own] = row.sides
  const tone = toneOfRow(row)
  return (
    <>
      <span data-cell="without">
        <i>{t('without ', 'sem ')}</i>
        {valueOf(language, 'read', without)}
      </span>
      <span data-cell="with">
        <i>{t('with ', 'com ')}</i>
        {valueOf(language, 'read', own)}
      </span>
      <b data-cell="change" data-tone={tone}>
        {percent(language, 100 * (own.value / (without.value || 1) - 1))}
        {tone && <i>{` ${judgementOf(language, row)}`}</i>}
      </b>
      {lost && <Lost row={filled(rows, 'factsRead')} />}
    </>
  )
}

/** Whether the change of the row stands without a colour, which the note under its name explains. */
function uncoloured(language: LanguageId, rows: Row[]): boolean {
  const row = filled(rows, 'read')
  if (!row || row.proven || row.unasked) return false
  const [without, own] = row.sides.map((side) => valueOf(language, 'read', side))
  return without !== own
}

/** All examples of a test as one row above them, so that the whole answer is read without opening anything. */
export function Average({ rows, proofs, kind, lost }: Averaged) {
  const { t, language } = useLanguage()
  if (proofs.length < 2 || !filled(rows, 'read')) return null
  const count = int(language, proofs.length)
  return (
    <div className="s-average">
      <p>
        {t(`Average of ${count} ${kind}`, `Média de ${count} ${kind}`)}
        <small>
          {uncoloured(language, rows) && t('No colour: not clear yet', 'Sem cor: ainda não é claro')}
        </small>
      </p>
      <div className="s-numbers">
        <Read rows={rows} lost={lost} />
      </div>
    </div>
  )
}
