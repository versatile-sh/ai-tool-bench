import { besideWorkWords } from '../../../src/data/counted.ts'
import { PHASES, type BesideWork, type Phase, type Stages } from '../../../src/data/scorecard.ts'
import { vars } from '../../kit/cx.ts'
import type { RollClay } from '../roll.tsx'
import { useLanguage } from '../use-language.ts'
import { duration, PHASE_NAMES } from './words.ts'
import '../../kit/styles/stage.css'

/** Parts under this share are too small for a roll of clay, so a small tile stands for them. */
const SHORT = 0.09

/** The clay of each part. The first and the last one are both plain, and the last one is paler. */
const CLAY: Partial<Record<Phase, RollClay>> = { working: 'pigment', tools: 'block' }

const totalOf = (stages: Stages): number => PHASES.reduce((sum, phase) => sum + stages[phase], 0)

/** A number stays on one line with its unit. */
const unbroken = (text: string): string => text.replace(' ', '\u00a0')

/** The time of one job, one groove per side on the same scale, with a roll for each part and the seconds under it. */
export function StageBars({
  sides,
  name,
  besideWork,
}: {
  sides: [Stages, Stages]
  name: string
  besideWork?: BesideWork
}) {
  const { t, language } = useLanguage()
  const longest = Math.max(...sides.map(totalOf), 1)
  const shown = PHASES.filter((phase) => phase !== 'rest' || sides.some((side) => side.rest > 0))
  return (
    <div className="s-stages">
      {sides.map((side, index) => (
        <div key={index} data-side={index ? 'with' : 'without'}>
          <p>
            <span>{index ? name : t('Without', 'Sem')}</span>
            <b>{duration(language, totalOf(side))}</b>
          </p>
          <span className="k-groove" aria-hidden="true">
            <span className="s-bar">
              {shown.map((phase) => {
                const share = side[phase] / longest
                return (
                  share > 0 && (
                    <i
                      key={phase}
                      className="k-roll"
                      data-phase={phase}
                      data-tone={CLAY[phase]}
                      data-short={share < SHORT || undefined}
                      style={vars({ '--share': share })}
                    />
                  )
                )
              })}
            </span>
          </span>
          <dl>
            {shown.map((phase) => (
              <div key={phase}>
                <dt>
                  <i className="k-bead" data-phase={phase} data-tone={CLAY[phase]} aria-hidden="true" />
                  {PHASE_NAMES[phase][language]}
                </dt>
                <dd>
                  {duration(language, side[phase])}
                  {phase === 'working' && side.reasoning !== undefined && (
                    <small>
                      {t(
                        `at most ${unbroken(duration(language, side.reasoning))} of it reasoning`,
                        `no máximo ${unbroken(duration(language, side.reasoning))} de raciocínio`,
                      )}
                    </small>
                  )}
                </dd>
              </div>
            ))}
          </dl>
        </div>
      ))}
      {besideWork && <p className="s-untimed">{besideWorkWords(language, besideWork)}</p>}
    </div>
  )
}
