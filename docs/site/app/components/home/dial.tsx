import { gaugeAt } from '../../../src/gauge.ts'
import type { Tone } from '../../kit/state.tsx'
import { vars } from '../../kit/vars.ts'
import { Gauge } from '../gauge.tsx'
import { useLanguage } from '../use-language.ts'
import { angleOf } from './swing.ts'
import { useSwing } from './use-swing.ts'

/** Where the hand of the person is when the needle stands at `angle`. */
const handAt = (angle: number): number => gaugeAt(angle).hands[0][0]

/**
 * The gauge of the logo, large: the person pushes its needle to the measured change, from the side that the
 * needle goes to, and the ticks it moved past take the colour of the number. Without proof it only shakes.
 */
export function Dial({
  change,
  proven,
  price,
  tone,
}: {
  change: number
  proven: boolean
  price: boolean
  tone: Tone
}) {
  const { t } = useLanguage()
  const to = proven ? angleOf(change) : 90
  const { angle, pose } = useSwing(to, proven)
  const back = to < 90
  const shown = back ? 180 - angle : angle
  return (
    <figure
      className="hf-gauge"
      aria-hidden="true"
      data-tone={tone}
      style={vars({ '--swing': `${shown - 90}deg`, '--reach': `${handAt(90) - handAt(shown)}px` })}
    >
      <figcaption className="hf-scale" data-at="same">
        {t('no change', 'não muda')}
      </figcaption>
      <div data-back={back || undefined}>
        <Gauge at={shown} pose={{ ...pose, since: 90 }} />
      </div>
      <p className="hf-scale" data-at="ends">
        <span>{price ? t('costs more', 'mais caro') : t('more to read', 'mais para ler')}</span>
        <span>{price ? t('costs less', 'mais barato') : t('less to read', 'menos para ler')}</span>
      </p>
    </figure>
  )
}
