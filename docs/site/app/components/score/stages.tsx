import { besideWorkWords } from '../../../src/data/counted.ts'
import { PHASES, type BesideWork, type Stages } from '../../../src/data/scorecard.ts'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import { duration, PHASE_NAMES } from './words.ts'

const totalOf = (stages: Stages): number => PHASES.reduce((sum, phase) => sum + stages[phase], 0)

/** A number stays on one line with its unit. */
const unbroken = (text: string): string => text.replace(' ', '\u00a0')

/** The time of one job, one bar per side on the same scale, divided in parts with the seconds under it. */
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
          <span className="s-bar" aria-hidden="true">
            {shown.map((phase) => (
              <i
                key={phase}
                data-phase={phase}
                style={vars({ '--share': `${(100 * side[phase]) / longest}%` })}
              />
            ))}
          </span>
          <dl>
            {shown.map((phase) => (
              <div key={phase} data-phase={phase}>
                <dt>{PHASE_NAMES[phase][language]}</dt>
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
