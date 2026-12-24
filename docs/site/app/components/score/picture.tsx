import { isFilled, type Filled, type Scorecard } from '../../../src/data/scorecard.ts'
import { toneOfRow } from '../../../src/data/tone.ts'
import { whenSeen, type Tone } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import { valueOf } from './words.ts'

/** Two equal sides have no colour, nor has a gain of a side whose work got worse. */
const toneOf = (row: Filled): Tone | undefined => {
  const [without, own] = row.sides
  if (without.value === own.value) return undefined
  return toneOfRow(row) ?? (row.proven && row.doubt ? undefined : 'even')
}

const KEEPS = new Set<Filled['id']>(['factsRead', 'factsAnswer', 'right'])

/** What the tool loses of a measure that should stay whole, in the unit of the measure. */
const lostOf = ({ id, sides: [without, own] }: Filled): number =>
  KEEPS.has(id) ? Math.max(0, without.value - own.value) : 0

const share = (part: number, whole: number) => vars({ '--share': `${(100 * part) / whole}%` })

type Drawn = { card: Scorecard; main: Filled['id']; name: string; note?: string }

/** The main measure of a test as two bars on one scale in the colour of the result; the side without the tool is the paler one. */
export function Picture({ card, main, name, note }: Drawn) {
  const { t, language } = useLanguage()
  const row = card.rows.filter(isFilled).find((one) => one.id === main)
  if (!row) return null
  const longest = Math.max(row.sides[0].value, row.sides[1].value) || 1
  const tone = toneOf(row)
  const lost = tone === 'even' ? 0 : lostOf(row)
  return (
    <div className="s-picture-box">
      <dl className="s-picture">
        {row.sides.map((side, index) => (
          <div key={index} data-side={index ? 'with' : 'without'} data-tone={tone}>
            <dt>{index ? name : t('Without', 'Sem')}</dt>
            <dd>
              <span aria-hidden="true" className="k-grow" ref={whenSeen}>
                <i data-kept={(index && lost) || undefined} style={share(side.value, longest)} />
                {index > 0 && lost > 0 && <i style={share(lost, longest)} />}
              </span>
              <b>
                {valueOf(language, row.id, side)}
                {row.id === 'read' && ' tokens'}
              </b>
            </dd>
          </div>
        ))}
      </dl>
      {note && <p className="s-left">{note}</p>}
    </div>
  )
}
