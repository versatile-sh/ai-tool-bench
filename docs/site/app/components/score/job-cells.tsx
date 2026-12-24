import { isSlight } from '../../../src/data/duel.ts'
import type { Proof } from '../../../src/data/proofs.ts'
import { isFilled, type Filled, type MeasureId, type Row } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import { decimal, int, percent } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Tone } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { differenceOf, judgementOf, valueOf } from './words.ts'

/** What a whole job is compared by, without, with and the difference. */
export type JobColumn = 'price' | 'right' | 'wait' | 'total' | 'reasoned' | 'requests'

type Two = [en: string, pt: string]

const NAMED: Record<JobColumn, { name: Two; width: string }> = {
  price: { name: ['Price, $', 'Preço, US$'], width: '6.5rem' },
  right: { name: ['Right', 'Certas'], width: '8.5rem' },
  wait: { name: ['Wait', 'Espera'], width: '6.5rem' },
  total: { name: ['Total time', 'Tempo total'], width: '6.5rem' },
  reasoned: { name: ['Reasoning', 'Raciocínio'], width: '6.5rem' },
  requests: { name: ['Requests', 'Pedidos'], width: '5.25rem' },
}

const FACTS: Two = ['Facts', 'Fatos']

export const widthOf = (column: JobColumn): string => NAMED[column].width

export const nameOf = (column: JobColumn, facts: boolean): Two =>
  column === 'right' && facts ? FACTS : NAMED[column].name

export type Told = {
  columns: JobColumn[]
  facts: boolean
  /** No difference is coloured, because the agent never used the tool. */
  quiet: boolean
  /** The work of the whole test got worse, so no gain of a job is shown as one. */
  doubt: boolean
}

/** One measure as a row says it; `judged` is the word under an average that is more than chance. */
export type Said = {
  without: string
  own: string
  difference: string
  tone?: Tone
  judged?: string
  /** The number stands without a colour for another reason than chance. */
  sure?: boolean
}

const signed = (language: LanguageId, gap: number): string =>
  gap === 0
    ? language === 'en'
      ? 'same'
      : 'igual'
    : `${gap > 0 ? '+' : '-'}${Number.isInteger(gap) ? int(language, Math.abs(gap)) : decimal(language, Math.abs(gap), 1)}`

/** Less is good for price, time, reasoning and requests; more is good only for right answers. */
const toneOf = (gap: number, higher = false): Tone | undefined =>
  gap === 0 ? undefined : gap > 0 === higher ? 'good' : 'bad'

function sized(language: LanguageId, [without, own]: [number, number]): Pick<Said, 'difference' | 'tone'> {
  if (!without) return { difference: signed(language, own), tone: toneOf(own) }
  const change = 100 * (own / without - 1)
  return { difference: percent(language, change), tone: isSlight(change) ? undefined : toneOf(change) }
}

const priceIn = (language: LanguageId, value: number): string => decimal(language, value, value < 1 ? 3 : 2)

const tenths = (gap: number): number => Math.round(gap * 10) / 10

/** What one job says; a gain where fewer runs came out right, or where the work of the test got worse, has no colour. */
export function jobOf(
  language: LanguageId,
  column: JobColumn,
  proof: Proof,
  doubt: boolean,
): Said | undefined {
  const said = saidOf(language, column, proof)
  const [without, own] = proof.right ?? []
  const fewer = without !== undefined && own !== undefined && own.passed < without.passed
  return said?.tone === 'good' && column !== 'right' && (doubt || fewer)
    ? { ...said, tone: undefined, sure: true }
    : said
}

function saidOf(language: LanguageId, column: JobColumn, proof: Proof): Said | undefined {
  if (column === 'price') {
    const [without, own] = proof.value.map((value) => priceIn(language, value))
    return { without: without!, own: own!, ...sized(language, proof.value) }
  }
  if (column === 'right') {
    if (!proof.right) return undefined
    const [without, own] = proof.right.map(
      ({ passed, total }) =>
        `${int(language, passed)} ${language === 'en' ? 'of' : 'de'} ${int(language, total)}`,
    )
    const gap = proof.right[1].passed - proof.right[0].passed
    return { without: without!, own: own!, difference: signed(language, gap), tone: toneOf(gap, true) }
  }
  const values = proof.measures?.find((measure) => measure.id === column)?.value
  if (!values) return undefined
  const [without, own] = values.map((value) => valueOf(language, column as MeasureId, { value }))
  if (column !== 'requests') return { without: without!, own: own!, ...sized(language, values) }
  const gap = tenths(values[1] - values[0])
  return { without: without!, own: own!, difference: signed(language, gap), tone: toneOf(gap) }
}

function gapOf(language: LanguageId, column: JobColumn, row: Filled): string {
  const [{ value: without }, { value: own }] = row.sides
  if (row.id === 'factsAnswer') return differenceOf(language, row)
  if (column === 'right' || column === 'requests') return signed(language, tenths(own - without))
  return sized(language, [without, own]).difference
}

/** One measure over all jobs of a test: the average, and a colour only where it is more than chance. */
export function averageOf(
  language: LanguageId,
  column: JobColumn,
  rows: Row[],
  facts = false,
): Said | undefined {
  const row = rows.find(({ id }) => id === (column === 'right' && facts ? 'factsAnswer' : column))
  if (!row || !isFilled(row)) return undefined
  const [without, own] = row.sides.map((side) =>
    column === 'price' ? priceIn(language, side.value) : valueOf(language, row.id, side),
  )
  const tone = toneOfRow(row)
  const said = {
    without: without!,
    own: own!,
    difference: gapOf(language, column, row),
    tone,
    judged: tone && judgementOf(language, row),
  }
  return Object.assign(said, !said.tone && (row.proven || row.unasked) && { sure: true })
}

/** A value apart from the unit or the total that the value after it says again. */
function parted(without: string, own: string): [value: string, shared: string] {
  const shared = / (?:of|de) \d+$| ?[^\d\s.,]+$/.exec(without)?.[0] ?? ''
  const same = shared !== '' && own.endsWith(shared) && /^[\d.,]+$/.test(without.slice(0, -shared.length))
  return same ? [without.slice(0, -shared.length), shared] : [without, '']
}

/** Both sides measure by measure: one row of changes on a wide page, a small table under its name on a narrow one. */
function Cells({ told, of }: { told: Told; of: (column: JobColumn) => Said | undefined }) {
  const { t } = useLanguage()
  return (
    <span className="s-job-cells">
      <span className="s-job-names" aria-hidden="true">
        <span />
        <span>{t('Without', 'Sem')}</span>
        <span>{t('With', 'Com')}</span>
        <span>{t('Change', 'Diferença')}</span>
      </span>
      {told.columns.map((column) => {
        const said = of(column)
        const [value, shared] = said ? parted(said.without, said.own) : ['', '']
        return (
          <span key={column} className="s-job-cell" data-cell={column}>
            <span className="s-job-name">{t(...nameOf(column, told.facts))}</span>
            {!said && <span data-side="none">{t('not measured', 'não medido')}</span>}
            {said && (
              <>
                <span data-side="without">
                  <em>{t('without ', 'sem ')}</em>
                  {value}
                  {shared && <span className="s-job-shared">{shared}</span>}
                </span>
                <span data-side="with">
                  <em>{t('with ', 'com ')}</em>
                  {said.own}
                </span>
                <b data-tone={told.quiet ? undefined : said.tone}>{said.difference}</b>
                {said.judged && !told.quiet && <small data-tone={said.tone}>{said.judged}</small>}
              </>
            )}
          </span>
        )
      })}
    </span>
  )
}

export function JobCells({ proof, told }: { proof: Proof; told: Told }) {
  const { language } = useLanguage()
  return <Cells told={told} of={(column) => jobOf(language, column, proof, told.doubt)} />
}

export function AverageCells({ rows, told }: { rows: Row[]; told: Told }) {
  const { language } = useLanguage()
  return <Cells told={told} of={(column) => averageOf(language, column, rows, told.facts)} />
}
