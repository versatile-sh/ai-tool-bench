import type { Proof } from '../../../src/data/proofs.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { isFilled, type Filled, type Row } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import { int, percent } from '../../../src/format.ts'
import { State } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { AverageCells, averageOf, type Told } from './job-cells.tsx'
import { judgementOf, valueOf } from './words.ts'

type Averaged = {
  rows: Row[]
  proofs: Proof[]
  /** What the rows are, in the words that follow their number. */
  kind: string
  /** The columns of whole jobs; a test of single steps has none. */
  job?: Told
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

/** Whether one change of the row stands without a colour, which the note under its name explains. */
function uncoloured(language: LanguageId, rows: Row[], job?: Told): boolean {
  if (job?.quiet) return false
  if (!job) {
    const row = filled(rows, 'read')
    if (!row || row.proven || row.unasked) return false
    const [without, own] = row.sides.map((side) => valueOf(language, 'read', side))
    return without !== own
  }
  return job.columns.some((column) => {
    const said = averageOf(language, column, rows, job.facts)
    return said !== undefined && !said.tone && !said.sure && said.without !== said.own
  })
}

/** All examples of a test as one row above them, so that the whole answer is read without opening anything. */
export function Average({ rows, proofs, kind, job, lost }: Averaged) {
  const { t, language } = useLanguage()
  if (proofs.length < 2 || !filled(rows, job ? 'price' : 'read')) return null
  const count = int(language, proofs.length)
  const time = job?.columns.find((column) => column === 'wait' || column === 'total')
  const timed = proofs.filter((proof) => proof.measures?.some(({ id }) => id === time)).length
  const notes = [
    uncoloured(language, rows, job) && t('No colour: may be chance', 'Sem cor: pode ser acaso'),
    time &&
      timed < proofs.length &&
      (time === 'wait'
        ? t(`wait from ${int(language, timed)} of ${count}`, `espera de ${int(language, timed)} de ${count}`)
        : t(`time from ${int(language, timed)} of ${count}`, `tempo de ${int(language, timed)} de ${count}`)),
  ].filter(Boolean)
  return (
    <div className="s-average">
      <p>
        {t(`Average of ${count} ${kind}`, `Média de ${count} ${kind}`)}
        <small>{notes.join(' · ')}</small>
      </p>
      <div className="s-numbers">
        {job ? <AverageCells rows={rows} told={job} /> : <Read rows={rows} lost={lost} />}
      </div>
    </div>
  )
}
