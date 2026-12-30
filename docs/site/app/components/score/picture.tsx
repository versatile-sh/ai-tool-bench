import { isFilled, type Filled, type Scorecard } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import type { Tone } from '../../figures/state.tsx'
import { Roll } from '../roll.tsx'
import { useLanguage } from '../use-language.ts'
import { valueOf } from './words.ts'

/** Two equal sides have no colour, nor has a gain of a side whose work got worse. */
const toneOf = (row: Filled): Tone | undefined => {
  const [without, own] = row.sides
  if (without.value === own.value) return undefined
  return toneOfRow(row) ?? (row.proven && row.doubt ? undefined : 'even')
}

type Drawn = { card: Scorecard; main: Filled['id']; name: string; note?: string }

/** The main measure of a test as two rolls on one scale, the dark one without the tool; the number with it has the dot of the result. */
export function Picture({ card, main, name, note }: Drawn) {
  const { t, language } = useLanguage()
  const row = card.rows.filter(isFilled).find((one) => one.id === main)
  if (!row) return null
  const longest = Math.max(row.sides[0].value, row.sides[1].value) || 1
  const tone = toneOf(row)
  return (
    <>
      <dl className="s-picture">
        {row.sides.map((side, index) => (
          <div key={index} data-side={index ? 'with' : 'without'} data-tone={tone}>
            <dt>{index ? name : t('Without', 'Sem')}</dt>
            <dd>
              <Roll share={side.value / longest} clay={index ? 'pigment' : 'block'} />
              <b>
                {valueOf(language, row.id, side)}
                {row.id === 'read' && ' tokens'}
              </b>
            </dd>
          </div>
        ))}
      </dl>
      {note && <p className="s-left">{note}</p>}
    </>
  )
}
