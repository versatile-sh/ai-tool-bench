import { isSlight } from '../../../src/data/duel.ts'
import { lostIn, type Proof } from '../../../src/data/proofs.ts'
import { isFilled, type Filled, type MeasureId, type Row } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import { decimal, int, percent } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import type { Tone } from '../../figures/state.tsx'
import { differenceOf, openingOf, valueOf, type Opening } from './words.ts'

/** What a whole job is compared by, without, with and the difference. */
export type JobColumn = 'price' | 'right' | 'wait' | 'total' | 'reasoned' | 'requests'

export type Told = {
  columns: JobColumn[]
  facts: boolean
  /** No difference is coloured, because the agent never used the tool. */
  quiet: boolean
}

/** One measure as a row says it. */
export type Said = {
  without: string
  own: string
  difference: string
  tone?: Tone
  /** The number stands without a colour for another reason than chance. */
  sure?: boolean
  /** Why the average proves nothing, where it does not. */
  opening?: Opening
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

/** What one job says about itself alone; a gain where something of its own was lost has no green. */
export function jobOf(language: LanguageId, column: JobColumn, proof: Proof): Said | undefined {
  const said = saidOf(language, column, proof)
  return said?.tone === 'good' && column !== 'right' && lostIn(proof) > 0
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
  }
  const sure = row.proven || row.unasked
  return Object.assign(said, !tone && (sure ? { sure: true } : { opening: openingOf(row) }))
}
